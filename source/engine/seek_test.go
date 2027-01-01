package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/golang/snappy"
	dem5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs"
	e5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/events"
	"github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/msg"
	st5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/sendtables"
	"google.golang.org/protobuf/proto"
)

func TestSeekStateLifecycle(t *testing.T) {
	vector := &fieldSpec{varType: "CUtlVector< CHandle< CBaseEntity > >", baseType: "CUtlVector"}
	elem := &fieldSpec{baseType: "CHandle"}
	field := func(path []int, spec *fieldSpec, v any) fieldUpdate {
		return fieldUpdate{path: path, spec: spec, val: v}
	}
	s := newSeekState()
	if err := s.apply([]entityOp{{index: 11, cmd: 2, classID: 22, serial: 3, updates: []fieldUpdate{
		field([]int{5}, vector, uint32(2)), field([]int{5, 0}, elem, uint32(101)), field([]int{5, 1}, elem, uint32(102)),
	}}}); err != nil {
		t.Fatal(err)
	}
	if err := s.apply([]entityOp{{index: 11, updates: []fieldUpdate{field([]int{5}, vector, uint32(1)), field([]int{5, 0}, elem, uint32(103))}}}); err != nil {
		t.Fatal(err)
	}
	full := s.fullOps()
	if len(full) != 1 || full[0].cmd != 2 || len(full[0].updates) != 2 || full[0].serial != 3 {
		t.Fatal(full)
	}
	for _, u := range full[0].updates {
		if reflect.DeepEqual(u.path, []int{5, 1}) {
			t.Fatal("stale vector slot in keyframe")
		}
	}
	if err := s.apply([]entityOp{{index: 11, cmd: 3}, {index: 11, cmd: 2, classID: 23, serial: 4}}); err != nil {
		t.Fatal(err)
	}
	full = s.fullOps()
	if len(full) != 1 || full[0].serial != 4 || full[0].classID != 23 || len(full[0].updates) != 0 {
		t.Fatal(full)
	}
	if err := s.apply([]entityOp{{index: 11, cmd: 3}}); err != nil || len(s.fullOps()) != 0 {
		t.Fatal(err)
	}
}

type seekDemoRecord struct {
	cmd        int32
	tick       int32
	start, end int
	payload    []byte
}

func readSeekRecords(data []byte) ([]seekDemoRecord, error) {
	r := bytes.NewReader(data[16:])
	var records []seekDemoRecord
	for r.Len() > 0 {
		start := len(data) - r.Len()
		cmd, e := binary.ReadUvarint(r)
		if e != nil {
			return nil, e
		}
		tick, e := binary.ReadUvarint(r)
		if e != nil {
			return nil, e
		}
		n, e := binary.ReadUvarint(r)
		if e != nil || n > uint64(r.Len()) {
			return nil, fmt.Errorf("invalid frame length at %d", start)
		}
		payload := data[len(data)-r.Len() : len(data)-r.Len()+int(n)]
		if _, e = r.Seek(int64(n), io.SeekCurrent); e != nil {
			return nil, e
		}
		typ := int32(cmd &^ 64)
		// Only retain decoded snapshot payloads; ordinary packets can stay raw.
		if typ == int32(msg.EDemoCommands_DEM_FullPacket) {
			if cmd&64 != 0 {
				payload, e = snappy.Decode(nil, payload)
				if e != nil {
					return nil, e
				}
			}
		} else {
			payload = nil
		}
		records = append(records, seekDemoRecord{typ, int32(tick), start, len(data) - r.Len(), payload})
	}
	return records, nil
}

// Parse network messages from a FullPacket without needing a sequential parser.
func decodeSeekPacket(data []byte) (*msg.CSVCMsg_PacketEntities, uint32, error) {
	pos := 0
	limit := len(data) * 8
	read := func(n int) uint32 {
		var v uint32
		for i := 0; i < n; i++ {
			if pos < limit && data[pos/8]&(1<<uint(pos%8)) != 0 {
				v |= 1 << i
			}
			pos++
		}
		return v
	}
	var pe *msg.CSVCMsg_PacketEntities
	var tick uint32
	for limit-pos >= 8 {
		typ := read(6)
		switch typ & 0x30 {
		case 16:
			typ = typ&15 | read(4)<<4
		case 32:
			typ = typ&15 | read(8)<<4
		case 48:
			typ = typ&15 | read(28)<<4
		}
		var n uint32
		for shift := uint(0); shift < 35; shift += 7 {
			b := read(8)
			n |= (b & 127) << shift
			if b&128 == 0 {
				break
			}
		}
		if uint64(n)*8 > uint64(max(0, limit-pos)) {
			return nil, 0, fmt.Errorf("truncated keyframe net message")
		}
		raw := make([]byte, n)
		for i := range raw {
			raw[i] = byte(read(8))
		}
		switch typ {
		case 4:
			var m msg.CNETMsg_Tick
			if err := proto.Unmarshal(raw, &m); err != nil {
				return nil, 0, err
			}
			tick = m.GetTick()
		case 55:
			if pe != nil {
				return nil, 0, fmt.Errorf("duplicate entity snapshot")
			}
			pe = &msg.CSVCMsg_PacketEntities{}
			if err := proto.Unmarshal(raw, pe); err != nil {
				return nil, 0, err
			}
		default:
			return nil, 0, fmt.Errorf("unexpected one-shot or startup net message %d in keyframe", typ)
		}
	}
	if pe == nil || tick == 0 || pe.GetServerTick() != tick || pe.GetLegacyIsDelta() || pe.GetDeltaFrom() != 0 || pe.GetUpdatedEntries() == 0 {
		return nil, 0, fmt.Errorf("not a self-contained full entity packet")
	}
	return pe, tick, nil
}

var seekScalarProps = []string{
	"m_iHealth", "m_iTeamNum", "m_lifeState", "m_ArmorValue", "m_angEyeAngles", "m_flSimulationTime",
	"CBodyComponent.m_cellX", "CBodyComponent.m_cellY", "CBodyComponent.m_cellZ",
	"CBodyComponent.m_vecX", "CBodyComponent.m_vecY", "CBodyComponent.m_vecZ", "CBodyComponent.m_angRotation",
	"CBodyComponent.m_hModel", "CBodyComponent.m_MeshGroupMask", "m_vecZ", "m_vecX", "m_vecY",
	"m_bIsScoped", "m_bIsDefusing", "m_flFlashDuration", "m_flFlashMaxAlpha",
	"m_pWeaponServices.m_hActiveWeapon", "m_pWeaponServices.m_hLastWeapon",
	"m_hPlayerPawn", "m_bPawnIsAlive", "m_iPawnHealth", "m_iPawnArmor", "m_iMVPs",
	"m_pInGameMoneyServices.m_iAccount", "m_iScore", "m_iTeamNum", "m_szPlayerName",
	"m_hOwnerEntity", "m_hOuter", "m_iItemDefinitionIndex", "m_nSubclassID", "m_iItemIDLow", "m_iItemIDHigh",
	"m_bSilencerOn", "m_weaponMode", "m_iClip1", "m_nFallbackPaintKit", "m_nWeaponGameplayAnimState", "m_iWeaponGameplayAnimState", "m_nWeaponGameplayAnimStateTimestamp",
	"m_flFallbackWear", "m_nFallbackSeed", "m_nFallbackStatTrak", "m_hThrower", "m_bDidSmokeEffect",
	"m_nSmokeEffectTickBegin", "m_nVoxelFrameDataSize", "m_nVoxelUpdate", "m_vSmokeDetonationPos", "m_flC4Blow", "m_flDefuseCountDown", "m_bBombTicking", "m_bBombDefused",
	"m_fireCount", "m_nFireEffectTickBegin", "m_iReapplyProvisionParity",
	"m_pGameRules.m_fRoundStartTime", "m_pGameRules.m_iRoundTime", "m_pGameRules.m_bFreezePeriod",
	"m_pGameRules.m_totalRoundsPlayed", "m_pGameRules.m_nRoundStartCount", "m_pGameRules.m_nRoundEndCount",
	"m_pGameRules.m_iRoundWinStatus", "m_pGameRules.m_eRoundWinReason", "m_pGameRules.m_iRoundEndWinnerTeam",
	"m_pGameRules.m_bBombPlanted", "m_pGameRules.m_bBombDropped",
}
var seekArrayProps = []string{"m_pWeaponServices.m_hMyWeapons", "m_aPlayers", "m_aPlayerPawn", "m_Attributes", "CBodyComponent.m_SerializePoseRecipeAG2Dynamic", "CBodyComponent.m_SerializePoseRecipeAG2Slots"}

func seekEntitySignature(entities map[int]st5.Entity) []string {
	ids := make([]int, 0, len(entities))
	for id := range entities {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	var lines []string
	for _, id := range ids {
		e := entities[id]
		lines = append(lines, fmt.Sprintf("%d/%d/%s", e.ID(), e.SerialNum(), e.ServerClass().Name()))
		for _, key := range seekScalarProps {
			if v, ok := e.PropertyValue(key); ok && v.Any != nil {
				lines = append(lines, fmt.Sprintf("%d:%s=%#v", id, key, v.Any))
			}
		}
		if e.ServerClass().Name() == "CSmokeGrenadeProjectile" && smokeField(e, "m_bDidSmokeEffect") == true {
			lines = append(lines, fmt.Sprintf("%d:smokeJournal=%x", id, sha256.Sum256(readSmokeJournal(e))))
		}
		for _, key := range seekArrayProps {
			if value, ok := e.PropertyValue(key); ok {
				if a, ok := value.Any.([]any); ok {
					lines = append(lines, fmt.Sprintf("%d:%s:length=%d", id, key, len(a)))
					for i := range a {
						prefix := fmt.Sprintf("%s.%04d", key, i)
						if key != "m_Attributes" && !strings.HasSuffix(key, "AG2Slots") {
							if v, ok := e.PropertyValue(prefix); ok && v.Any != nil {
								lines = append(lines, fmt.Sprintf("%d:%s=%#v", id, prefix, v.Any))
							}
						}
						if key == "m_Attributes" || strings.HasSuffix(key, "AG2Slots") {
							for _, sub := range []string{".m_iAttributeDefinitionIndex", ".m_iRawValue32", ".m_flInitialValue", ".m_nRefundableCurrency", ".m_bSetBonus", ".m_topology"} {
								if v, ok := e.PropertyValue(prefix + sub); ok && v.Any != nil {
									lines = append(lines, fmt.Sprintf("%d:%s=%#v", id, prefix+sub, v.Any))
								}
							}
						}
					}
				}
			}
		}
		for i := 13; i <= 17; i++ {
			key := fmt.Sprintf("m_pWeaponServices.m_iAmmo.%04d", i)
			if v, ok := e.PropertyValue(key); ok && v.Any != nil {
				lines = append(lines, fmt.Sprintf("%d:%s=%#v", id, key, v.Any))
			}
		}
	}
	return lines
}

// Reconstruct a stand-alone stream from the original signon and exactly one
// later FullPacket, followed by subsequent regular packets. No earlier
// gameplay/entity delta is included. Compare that decoded state and subsequent
// tick against linear playback of the same file.
func TestIndependentSeekRoundTrip(t *testing.T) {
	path := os.Getenv("CSGO2_TEST_SEEK_OUTPUT")
	if path == "" {
		t.Skip("set CSGO2_TEST_SEEK_OUTPUT")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readSeekRecords(data)
	if err != nil {
		t.Fatal(err)
	}
	var indices []int
	firstPacket := -1
	var last int32
	var previous int32
	var serverOrigin uint32
	for i, r := range records {
		if r.cmd == int32(msg.EDemoCommands_DEM_Packet) && firstPacket < 0 {
			firstPacket = r.start
		}
		if r.cmd == int32(msg.EDemoCommands_DEM_Stop) {
			last = r.tick
		}
		if r.cmd != int32(msg.EDemoCommands_DEM_FullPacket) {
			continue
		}
		if len(indices) > 0 && r.tick-previous > seekIntervalTicks {
			t.Fatalf("snapshot gap %d ticks", r.tick-previous)
		}
		if len(indices) == 0 && r.tick != 1 {
			t.Fatal("missing initial keyframe")
		}
		previous = r.tick
		indices = append(indices, i)
		var fp msg.CDemoFullPacket
		if err = proto.Unmarshal(r.payload, &fp); err != nil {
			t.Fatal(err)
		}
		pe, server, err := decodeSeekPacket(fp.GetPacket().GetData())
		if err != nil {
			t.Fatalf("tick %d: %v", r.tick, err)
		}
		if len(indices) == 1 {
			serverOrigin = server - uint32(r.tick)
		}
		if server != serverOrigin+uint32(r.tick) || pe.GetUpdatedEntries() < 10 {
			t.Fatalf("invalid keyframe tick %d", r.tick)
		}
		if i == 0 || records[i-1].tick != r.tick || records[i-1].cmd != int32(msg.EDemoCommands_DEM_Packet) {
			t.Fatalf("snapshot not after matching live packet at %d", r.tick)
		}
	}
	if len(indices) < 2 || firstPacket < 0 || last-previous >= seekIntervalTicks {
		t.Fatalf("insufficient seek coverage: %d snapshots", len(indices))
	}
	// Sample across all intervals and round boundaries, including the final snapshot.
	var picked []int
	stride := max(1, len(indices)/20)
	for i := 1; i < len(indices); i += stride {
		picked = append(picked, indices[i])
	}
	if picked[len(picked)-1] != indices[len(indices)-1] {
		picked = append(picked, indices[len(indices)-1])
	}
	targets := map[int]bool{}
	for _, i := range picked {
		a := int(records[i].tick)
		targets[a] = true
		targets[min(a+32, int(last))] = true
	}
	expected := map[int][]string{}
	linear := dem5.NewParser(bufio.NewReader(bytes.NewReader(data)))
	linear.RegisterEventHandler(func(e5.FrameDone) {
		tick := linear.GameState().IngameTick()
		if targets[tick] {
			expected[tick] = seekEntitySignature(linear.GameState().Entities())
		}
	})
	if err = linear.ParseToEnd(); err != nil {
		t.Fatal(err)
	}
	linear.Close()
	results, smokeComparisons := 0, 0
	for _, i := range picked {
		a := records[i].tick
		end := min(a+32, last)
		var out bytes.Buffer
		out.Write(data[:firstPacket])
		out.Write(data[records[i].start:records[i].end])
		for _, r := range records[i+1:] {
			if r.tick > end || r.cmd == int32(msg.EDemoCommands_DEM_Stop) {
				break
			}
			if r.cmd == int32(msg.EDemoCommands_DEM_Packet) {
				out.Write(data[r.start:r.end])
			}
		}
		raw, _ := proto.Marshal(&msg.CDemoStop{})
		appendDemoFrame(&out, int32(msg.EDemoCommands_DEM_Stop), end, raw, false)
		spawn := out.Len()
		appendDemoFrame(&out, int32(msg.EDemoCommands_DEM_SpawnGroups), end, nil, false)
		info := out.Len()
		raw, _ = proto.Marshal(&msg.CDemoFileInfo{PlaybackTicks: proto.Int32(end), PlaybackFrames: proto.Int32(end), PlaybackTime: proto.Float32(float32(end) / 64)})
		appendDemoFrame(&out, int32(msg.EDemoCommands_DEM_FileInfo), end, raw, false)
		b := out.Bytes()
		binary.LittleEndian.PutUint32(b[8:12], uint32(info))
		binary.LittleEndian.PutUint32(b[12:16], uint32(spawn))
		parser := dem5.NewParser(bufio.NewReader(bytes.NewReader(b)))
		got := map[int][]string{}
		parser.RegisterEventHandler(func(e5.FrameDone) {
			tick := parser.GameState().IngameTick()
			if tick == int(a) || tick == int(end) {
				got[tick] = seekEntitySignature(parser.GameState().Entities())
			}
		})
		err = parser.ParseToEnd()
		parser.Close()
		if err != nil {
			t.Fatalf("seek %d: %v", a, err)
		}
		for _, k := range []int{int(a), int(end)} {
			if len(expected[k]) == 0 || len(got[k]) == 0 {
				t.Fatalf("missing state at %d (origin %d)", k, a)
			}
			if !reflect.DeepEqual(expected[k], got[k]) {
				for n := 0; n < min(len(expected[k]), len(got[k])); n++ {
					if expected[k][n] != got[k][n] {
						t.Fatalf("seek %d, tick %d mismatch (%d/%d fields):\nlinear: %s\nseek:   %s", a, k, len(expected[k]), len(got[k]), expected[k][n], got[k][n])
					}
				}
				t.Fatalf("seek %d tick %d field count mismatch %d != %d", a, k, len(expected[k]), len(got[k]))
			}
			for _, line := range got[k] {
				if strings.Contains(line, ":smokeJournal=") {
					smokeComparisons++
					break
				}
			}
			results++
		}
	}
	t.Logf("full keyframes=%d, max interval=%d ticks; independent seek starts=%d, matching state comparisons=%d (smoke-bearing comparisons=%d)", len(indices), seekIntervalTicks, len(picked), results, smokeComparisons)
}
