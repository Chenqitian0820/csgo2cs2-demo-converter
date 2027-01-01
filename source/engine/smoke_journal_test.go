package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"testing"

	dem5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs"
	events5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/events"
	"github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/msg"
	st5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/sendtables"
	"google.golang.org/protobuf/proto"
)

func validateSmokeJournal(data []byte) (count int, err error) {
	for off := 0; off < len(data); count++ {
		if len(data)-off < 4 {
			return count, fmt.Errorf("truncated journal header")
		}
		seq := int(binary.LittleEndian.Uint16(data[off:]))
		length := int(binary.LittleEndian.Uint16(data[off+2:]))
		off += 4
		if seq != count || length < 3 || length > len(data)-off {
			return count, fmt.Errorf("invalid frame %d length %d", seq, length)
		}
		payload := data[off : off+length]
		off += length
		if count == 0 && (payload[1]&1 == 0 || payload[2] == 0) {
			return count, fmt.Errorf("no initial seeds")
		}
		if payload[0] > 1 || payload[1]&^byte(3) != 0 {
			return count, fmt.Errorf("bad flags")
		}
		cursor := 2
		if payload[1]&1 != 0 {
			n := int(payload[cursor])
			cursor++
			if cursor+8*n >= length {
				return count, fmt.Errorf("truncated seeds")
			}
			for i := 0; i < n; i++ {
				if payload[cursor] >= 32 || payload[cursor+1] >= 32 || payload[cursor+2] >= 32 {
					return count, fmt.Errorf("bad seed")
				}
				cursor += 8
			}
		}
		if payload[1]&2 != 0 {
			if cursor+2 >= length {
				return count, fmt.Errorf("truncated mask count")
			}
			n := int(binary.LittleEndian.Uint16(payload[cursor:]))
			cursor += 2
			if cursor+10*n >= length {
				return count, fmt.Errorf("truncated masks")
			}
			for i := 0; i < n; i++ {
				if binary.LittleEndian.Uint16(payload[cursor:]) >= 512 {
					return count, fmt.Errorf("bad mask index")
				}
				cursor += 10
			}
		}
		if cursor >= length || cursor+1+20*int(payload[cursor]) != length {
			return count, fmt.Errorf("bad auxiliary section")
		}
	}
	return count, nil
}

func TestSyntheticSmokeJournal(t *testing.T) {
	for _, duration := range []uint32{1, 120, defaultSmokeTicks, maxSmokeTicks} {
		journal := syntheticSmokeJournal([3]float32{43, 70, -35}, duration)
		if journal.origin != [3]float32{43, 70, -35} || journal.capacity != 3072 {
			t.Fatal(journal)
		}
		count := int((duration + smokeStepTicks - 1) / smokeStepTicks)
		if len(journal.frames) != count {
			t.Fatalf("duration=%d got %d expected %d", duration, len(journal.frames), count)
		}
		for i, f := range journal.frames {
			if len(f.voxels) > journal.capacity || f.update != int32(i+1) || f.elapsed != uint32(i*smokeStepTicks) {
				t.Fatal("invalid journal frame")
			}
			if i > 0 && !bytes.HasPrefix(f.voxels, journal.frames[i-1].voxels) {
				t.Fatal("journal prefix changed")
			}
		}
		last := journal.frames[len(journal.frames)-1]
		if n, err := validateSmokeJournal(last.voxels); err != nil || n != count {
			t.Fatalf("n=%d %v", n, err)
		}
		if duration >= 120 && last.voxels[len(last.voxels)-3] != 1 {
			t.Fatal("missing stop seeding")
		}
	}
}
func fakeSmokeSchema() *donorSchema {
	names := []string{"m_bDidSmokeEffect", "m_nSmokeEffectTickBegin", "m_nVoxelFrameDataSize", "m_nVoxelUpdate", "m_VoxelFrameData", "m_vSmokeDetonationPos", "m_nRandomSeed", "m_hOwnerEntity", "m_hThrower", "m_iTeamNum"}
	ser := &serSpec{name: "CSmokeGrenadeProjectile", byName: map[string]int{}}
	for i, name := range names {
		ser.byName[name] = i
		ser.fields = append(ser.fields, &fieldSpec{name: name, baseType: "int32"})
	}
	ser.fields[4] = &fieldSpec{name: names[4], baseType: "CNetworkUtlVectorBase", varType: "CNetworkUtlVectorBase< uint8 >", encoder: "fixed8"}
	return &donorSchema{latestSer: map[string]*serSpec{ser.name: ser}, baselineClasses: map[string]int32{ser.name: 32}}
}
func TestSmokeLifecycleAndSnapshot(t *testing.T) {
	ds := fakeSmokeSchema()
	replay := grenadeReplay{active: map[int]grenadeEntity{}, syntheticSupported: true}
	seek := newSeekState()
	snap := projSnap{id: 42, sourceSerial: 7, className: "CSmokeGrenadeProjectile", owner: 2, x: 350, y: 210, z: -25}
	frame := tickFrame{roundNum: 1, projectiles: []projSnap{snap}}
	frame.players[2].team = 2
	apply := func(f tickFrame, tick uint32) {
		t.Helper()
		if err := seek.apply(replay.sync(ds, f, tick)); err != nil {
			t.Fatal(err)
		}
	}
	apply(frame, 100)
	frame.detonations = []grenadeDetonation{{id: 42, class: snap.className, owner: 2, position: [3]float32{400, 220, -20}, duration: 120}}
	apply(frame, 110)
	first := replay.active[42]
	if first.smokeFrame != 1 || first.until != 230 || first.snapshot.x != 400 {
		t.Fatal("detonation not initialized")
	}
	frame.projectiles = nil
	frame.detonations = nil
	for tick := uint32(111); tick < 230; tick++ {
		apply(frame, tick)
		last := replay.active[42]
		if last.snapshot.x != 400 || last.serial != first.serial {
			t.Fatal("lost stationary smoke")
		}
		rf, _ := ds.resolve(snap.className, "m_VoxelFrameData")
		op := seek.fullOps()[0]
		arr := make([]byte, last.smoke.capacity)
		for _, u := range op.updates {
			if len(u.path) == len(rf.path)+1 && reflect.DeepEqual(u.path[:len(rf.path)], rf.path) {
				arr[u.path[len(rf.path)]] = byte(toUint64(u.val))
			}
		}
		expected := last.smoke.frames[last.smokeFrame-1].voxels
		if !bytes.Equal(expected, arr[:len(expected)]) {
			t.Fatal("snapshot lost journal prefix")
		}
	}
	frame.projectiles = []projSnap{snap}
	frame.smokeExpired = []int{42}
	apply(frame, 230)
	if len(seek.fullOps()) != 0 {
		t.Fatal("expired smoke remained")
	}
	frame.smokeExpired = nil
	apply(frame, 231)
	if len(seek.fullOps()) != 0 {
		t.Fatal("expired source recreated smoke")
	}
	snap.sourceSerial++
	frame.projectiles = []projSnap{snap}
	apply(frame, 232)
	if len(seek.fullOps()) != 1 || replay.active[42].serial == first.serial {
		t.Fatal("new throw not restored")
	}
	frame.detonations = []grenadeDetonation{{id: 42, class: snap.className, owner: 2}}
	apply(frame, 233)
	apply(tickFrame{roundNum: 2}, 234)
	if len(seek.fullOps()) != 0 {
		t.Fatal("round reset leaked smoke")
	}
}

func TestRecordedSmokeLifetime(t *testing.T) {
	frames := make([]tickFrame, 200)
	for i := range frames {
		frames[i].roundNum = 1
	}
	frames[3].detonations = []grenadeDetonation{{id: 1, class: "CSmokeGrenadeProjectile"}}
	frames[133].smokeExpired = []int{1}
	prepareSmokeLifetimes(frames)
	if frames[3].detonations[0].duration != 130 {
		t.Fatal("source duration ignored")
	}
}

func readSmokeJournal(e st5.Entity) []byte {
	size := int(toUint64(smokeField(e, "m_nVoxelFrameDataSize")))
	if size < 1 || size > maxSmokeVoxelCapacity {
		return nil
	}
	b := make([]byte, size)
	if a, ok := smokeField(e, "m_VoxelFrameData").([]any); ok && len(a) >= size {
		for i := range b {
			b[i] = byte(toUint64(a[i]))
		}
	} else {
		for i := range b {
			b[i] = byte(toUint64(smokeField(e, fmt.Sprintf("m_VoxelFrameData.%04d", i))))
		}
	}
	return b
}

func TestOutputSmokeJournal(t *testing.T) {
	path := os.Getenv("CSGO2_TEST_SMOKE_OUTPUT")
	if path == "" {
		t.Skip("set CSGO2_TEST_SMOKE_OUTPUT")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p := dem5.NewParser(bufio.NewReader(f))
	defer p.Close()
	type key struct{ id, serial int }
	type sample struct {
		update int
		origin [3]float32
		data   []byte
	}
	tracks := map[key]sample{}
	updates, smokeTicks, maxFrame, ended := 0, 0, 0, 0
	prior := map[key]bool{}
	p.RegisterEventHandler(func(events5.FrameDone) {
		current := map[key]bool{}
		for _, e := range p.GameState().Entities() {
			if e.ServerClass().Name() != "CSmokeGrenadeProjectile" || smokeField(e, "m_bDidSmokeEffect") != true {
				continue
			}
			k := key{e.ID(), e.SerialNum()}
			current[k] = true
			smokeTicks++
			u := int(toUint64(smokeField(e, "m_nVoxelUpdate")))
			if u < 1 {
				t.Fatalf("smoke %v has no voxel update", k)
			}
			old, exists := tracks[k]
			origin, ok := smokeOrigin(e)
			if !ok {
				t.Fatal("missing origin")
			}
			if exists && origin != old.origin {
				t.Fatal("smoke origin shifted")
			}
			if exists && u == old.update {
				continue
			}
			data := readSmokeJournal(e)
			n, err := validateSmokeJournal(data)
			if err != nil || n != u || len(data) == 0 {
				t.Fatalf("smoke %v update=%d records=%d len=%d error=%v", k, u, n, len(data), err)
			}
			if exists && (u < old.update || !bytes.HasPrefix(data, old.data)) {
				t.Fatal("journal history lost")
			}
			tracks[k] = sample{u, origin, data}
			updates++
			maxFrame = max(maxFrame, u)
		}
		for k := range prior {
			if !current[k] {
				ended++
			}
		}
		prior = current
	})
	if err = p.ParseToEnd(); err != nil {
		t.Fatal(err)
	}
	if len(tracks) == 0 || maxFrame < 5 || ended == 0 {
		t.Fatalf("insufficient smoke coverage: %d %d %d", len(tracks), maxFrame, ended)
	}
	t.Logf("smoke lifetimes=%d, journal updates=%d, active smoke-ticks=%d, longest journal=%d records, removals=%d", len(tracks), updates, smokeTicks, maxFrame, ended)
}

// Source-to-output validation for a real demo; pass the original and its native
// donor, then the exact round window used for conversion.
func TestSmokeSourceRoundTrip(t *testing.T) {
	source, donor, output := os.Getenv("CSGO2_TEST_SMOKE_SOURCE"), os.Getenv("CSGO2_TEST_SMOKE_DONOR"), os.Getenv("CSGO2_TEST_SMOKE_OUTPUT")
	if source == "" || donor == "" || output == "" {
		t.Skip("set smoke source, donor and output paths")
	}
	roundStart, roundEnd := 0, 0
	fmt.Sscanf(os.Getenv("CSGO2_TEST_SMOKE_ROUNDS"), "%d:%d", &roundStart, &roundEnd)
	ds, err := loadDonorSchema(donor)
	if err != nil {
		t.Fatal(err)
	}
	metas, frames, err := parseCsgoDemo(source, ds, roundStart, roundEnd)
	if err != nil {
		t.Fatal(err)
	}
	prepareSmokeLifetimes(frames)
	base := ds.startServerTick
	if base == 0 {
		base = 1487
	}
	type expectedKey struct {
		tick uint32
		pos  [3]float32
	}
	type expectedState struct {
		duration uint32
		owner    int
		seen     int
		last     uint32
	}
	expected := map[expectedKey]*expectedState{}
	for i, frame := range frames {
		for _, e := range frame.detonations {
			if e.class == "CSmokeGrenadeProjectile" {
				k := expectedKey{base + uint32(i), e.position}
				expected[k] = &expectedState{duration: e.duration, owner: e.owner}
			}
		}
	}
	f, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p := dem5.NewParser(bufio.NewReader(f))
	defer p.Close()
	p.RegisterEventHandler(func(events5.FrameDone) {
		for _, e := range p.GameState().Entities() {
			if e.ServerClass().Name() != "CSmokeGrenadeProjectile" || smokeField(e, "m_bDidSmokeEffect") != true {
				continue
			}
			origin, ok := smokeOrigin(e)
			if !ok {
				t.Error("missing smoke origin")
				continue
			}
			begin := uint32(toUint64(smokeField(e, "m_nSmokeEffectTickBegin")))
			k := expectedKey{begin, origin}
			want, ok := expected[k]
			if !ok {
				t.Errorf("unexpected detonation tick/position: %+v", k)
				continue
			}
			if want.owner >= 0 {
				h := uint32(toUint64(smokeField(e, "m_hThrower")))
				pawn := p.GameState().Entities()[int(h&0x3fff)]
				if pawn == nil {
					t.Errorf("missing smoke owner pawn: %+v", k)
					continue
				}
				handle := uint32(toUint64(smokeField(pawn, "m_hController")))
				controller := p.GameState().Entities()[int(handle&0x3fff)]
				if controller == nil || toUint64(smokeField(controller, "m_steamID")) != metas[want.owner].steamID {
					t.Errorf("wrong smoke owner SteamID: %+v", k)
				}
			}
			want.seen++
			want.last = base + uint32(p.GameState().IngameTick()-1)
		}
	})
	if err = p.ParseToEnd(); err != nil {
		t.Fatal(err)
	}
	for k, want := range expected {
		if want.seen == 0 {
			t.Fatalf("missing source smoke %+v", k)
		}
		last := min(k.tick+want.duration-1, base+uint32(len(frames))-1)
		if want.last != last {
			t.Fatalf("wrong smoke expiry %+v: last %d want %d", k, want.last, last)
		}
	}
	t.Logf("source-to-output: %d smoke positions, begin ticks, owners and lifetimes verified", len(expected))
}

func TestSmokeJournalWireEncodings(t *testing.T) {
	for _, encoder := range []string{"", "fixed8"} {
		ds := fakeSmokeSchema()
		ds.fileHeader = &msg.CDemoFileHeader{PatchVersion: proto.Int32(14165)}
		rf, _ := ds.resolve("CSmokeGrenadeProjectile", "m_VoxelFrameData")
		rf.spec.encoder = encoder
		got, err := smokeJournalSchema(ds)
		if err != nil {
			t.Fatalf("legacy smoke schema rejected: %v", err)
		}
		expected := "varuint8"
		if encoder == "fixed8" {
			expected = encoder
		}
		if got != expected {
			t.Fatalf("encoder=%q want=%q", got, expected)
		}
		updates := appendSmokeVoxels(nil, rf, 3072, []byte{0, 127, 128, 255}, nil)
		if len(updates) != 5 {
			t.Fatal("missing bytes")
		}
		var w bitWriter
		for _, u := range updates[1:] {
			if err = encodeFieldValue(&w, u.spec, u.val); err != nil {
				t.Fatal(err)
			}
		}
		expectedBytes := []byte{0, 127, 128, 1, 255, 1}
		if encoder == "fixed8" {
			expectedBytes = []byte{0, 127, 128, 255}
		}
		if !bytes.Equal(w.bytes(), expectedBytes) {
			t.Fatalf("encoder=%q got=%x expected=%x", encoder, w.bytes(), expectedBytes)
		}
	}
}

func TestSmokeLandingGeometry(t *testing.T) {
	// A sampled vertical wall shares its world position; moving the
	// original detonation by 20 units shifts that wall one local cell.
	var mask smokeMask
	for z := 14; z <= 22; z++ {
		for y := 12; y <= 20; y++ {
			mask.block(18, y, z)
		}
	}
	sample := nativeSmoke{origin: [3]float32{100, 200, 0}, capacity: 3072,
		frames: []nativeSmokeFrame{{elapsed: 0, update: 1, voxels: appendJournalRecord(nil, 0, createSmokeInitial(mask, []smokeGridPoint{{16, 16, 16}}, 2000))}}}
	origin := [3]float32{120, 200, 0}
	projected, _, local := localSmokeMask(origin, []nativeSmoke{sample})
	if !local || !projected.blocked(17, 16, 16) || projected.blocked(18, 16, 16) {
		t.Fatal("world-space mask was not reprojected")
	}
	generated, local := locationSmokeJournal(origin, defaultSmokeTicks, []nativeSmoke{sample})
	if !local || generated.origin != origin {
		t.Fatal("detonation point changed")
	}
	seeds, blocked, valid := parseSmokeInitial(generated.frames[0].voxels)
	if !valid || len(seeds) == 0 || !blocked.blocked(17, 16, 16) {
		t.Fatal("invalid location-derived mask")
	}
	for _, seed := range seeds {
		if blocked.blocked(seed[0], seed[1], seed[2]) {
			t.Fatal("smoke seeded inside wall")
		}
	}
	n, err := validateSmokeJournal(generated.frames[len(generated.frames)-1].voxels)
	if err != nil || n != len(generated.frames) {
		t.Fatal(n, err)
	}
	_, local = locationSmokeJournal([3]float32{1000, 200, 0}, defaultSmokeTicks, []nativeSmoke{sample})
	if local {
		t.Fatal("distant geometry sample incorrectly reused")
	}
}

func TestRealNativeGeometrySamples(t *testing.T) {
	path := os.Getenv("CSGO2_TEST_SMOKE_GEOMETRY_DONOR")
	if path == "" {
		t.Skip("set a native Dust2 donor path")
	}
	ds, err := loadDonorSchema(path)
	if err != nil {
		t.Fatal(err)
	}
	encoding, err := smokeJournalSchema(ds)
	if err != nil {
		t.Fatal(err)
	}
	tracks, readErr := loadNativeSmokeStarts(path, ds.fileHeader.GetMapName(), ds.fileHeader.GetAddons())
	if len(tracks) == 0 {
		t.Fatalf("no usable smoke geometry samples: %v", readErr)
	}
	matched := 0
	for _, track := range tracks {
		// Test a detonation one half-cell from a real native sample.
		point := track.origin
		point[0] += 10
		model, local := locationSmokeJournal(point, defaultSmokeTicks, tracks)
		if model.origin != point {
			t.Fatal("source landing point was replaced")
		}
		if local {
			matched++
		}
		seed, mask, valid := parseSmokeInitial(model.frames[0].voxels)
		if !valid || len(seed) == 0 {
			t.Fatal("invalid location model")
		}
		for _, s := range seed {
			if mask.blocked(s[0], s[1], s[2]) {
				t.Fatal("seed in blocked native cell")
			}
		}
		n, err := validateSmokeJournal(model.frames[len(model.frames)-1].voxels)
		if err != nil || n != len(model.frames) {
			t.Fatal(n, err)
		}
	}
	if matched == 0 {
		t.Fatal("no native geometry samples accepted")
	}
	t.Logf("real donor patch=%d, byte encoding=%s, %d valid geometry captures, %d nearby origins reconstructed", ds.fileHeader.GetPatchVersion(), encoding, len(tracks), matched)
}
