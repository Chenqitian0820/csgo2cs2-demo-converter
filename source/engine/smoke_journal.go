package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strings"
)

// The modern CS2 smoke stream consists of cumulative, little-endian records:
// sequence (u16), payload length (u16), then the simulation input payload.
// A heartbeat is three zero bytes; the first payload supplies seed cells
// and rejection-mask words. See cs2parser/docs/smokes.md for protocol notes.
// CS:GO does not record the CS2 collision-aware simulation inputs. This
// fallback approximates a ground-level cloud at the original detonation.
const (
	syntheticSmokeCapacity = 3072 // confirmed on native 14202 Dust2
	smokeStepTicks         = 7
	defaultSmokeTicks      = 18 * 64
	maxSmokeTicks          = 26 * 64
)

// The uint8 vector's wire encoder changed from unsigned varint to fixed8
// in newer demos. Its *journal contents* did not change. Both layouts
// represent identical bytes; appendSmokeVoxels already encodes each byte
// according to the selected serializer.
func smokeJournalSchema(ds *donorSchema) (string, error) {
	if ds.fileHeader == nil {
		return "", fmt.Errorf("missing demo header")
	}
	if ds.fileHeader.GetPatchVersion() <= 13963 {
		return "", fmt.Errorf("patch %d predates supported journal format", ds.fileHeader.GetPatchVersion())
	}
	field, err := ds.resolve("CSmokeGrenadeProjectile", "m_VoxelFrameData")
	if err != nil {
		return "", err
	}
	if !strings.Contains(field.spec.varType, "UtlVector") || !strings.Contains(field.spec.varType, "uint8") {
		return "", fmt.Errorf("unexpected voxel field type %q", field.spec.varType)
	}
	encoding := "varuint8"
	switch field.spec.encoder {
	case "": // uint8 defaults to unsigned varint in older SendTables.
	case "fixed8":
		encoding = "fixed8"
	default:
		return "", fmt.Errorf("unexpected voxel byte encoder %q", field.spec.encoder)
	}
	for _, name := range []string{"m_nVoxelFrameDataSize", "m_nVoxelUpdate", "m_nSmokeEffectTickBegin", "m_bDidSmokeEffect", "m_vSmokeDetonationPos"} {
		if _, err := ds.resolve("CSmokeGrenadeProjectile", name); err != nil {
			return "", err
		}
	}
	return encoding, nil
}

func smokeJournalSupported(ds *donorSchema) bool {
	_, err := smokeJournalSchema(ds)
	return err == nil
}

func appendJournalRecord(journal []byte, seq uint16, payload []byte) []byte {
	journal = binary.LittleEndian.AppendUint16(journal, seq)
	journal = binary.LittleEndian.AppendUint16(journal, uint16(len(payload)))
	return append(journal, payload...)
}

func smokeMorton(x, y, z int) int {
	var index int
	for bit := 0; bit < 5; bit++ {
		index |= ((x >> bit) & 1) << (3 * bit)
		index |= ((y >> bit) & 1) << (3*bit + 1)
		index |= ((z >> bit) & 1) << (3*bit + 2)
	}
	return index
}

type smokeGridPoint [3]int
type smokeMask [512]uint64

func (mask *smokeMask) block(x, y, z int) {
	if x < 0 || y < 0 || z < 0 || x >= 32 || y >= 32 || z >= 32 {
		return
	}
	i := smokeMorton(x, y, z)
	mask[i/64] |= uint64(1) << uint(i%64)
}
func (mask *smokeMask) blocked(x, y, z int) bool {
	if x < 0 || y < 0 || z < 0 || x >= 32 || y >= 32 || z >= 32 {
		return true
	}
	i := smokeMorton(x, y, z)
	return mask[i/64]&(uint64(1)<<uint(i%64)) != 0
}
func smokeMortonPoint(v int) smokeGridPoint {
	var p smokeGridPoint
	for bit := 0; bit < 5; bit++ {
		for axis := 0; axis < 3; axis++ {
			p[axis] |= ((v >> (3*bit + axis)) & 1) << bit
		}
	}
	return p
}

// Read the seed and geometry rejection sections of the native initial frame.
// Later records may include transient objects, bullets or HE changes and
// are intentionally NOT transplanted to unrelated moments of the old match.
func parseSmokeInitial(data []byte) ([]smokeGridPoint, smokeMask, bool) {
	var mask smokeMask
	if len(data) < 7 || binary.LittleEndian.Uint16(data) != 0 {
		return nil, mask, false
	}
	n := int(binary.LittleEndian.Uint16(data[2:]))
	if n < 3 || n > len(data)-4 {
		return nil, mask, false
	}
	p := data[4 : 4+n]
	if p[0] != 0 || p[1]&1 == 0 || p[1]&^byte(3) != 0 {
		return nil, mask, false
	}
	cursor := 3
	count := int(p[2])
	if count == 0 || cursor+8*count >= len(p) {
		return nil, mask, false
	}
	seeds := make([]smokeGridPoint, 0, count)
	for j := 0; j < count; j++ {
		a := smokeGridPoint{int(p[cursor]), int(p[cursor+1]), int(p[cursor+2])}
		if a[0] >= 32 || a[1] >= 32 || a[2] >= 32 {
			return nil, mask, false
		}
		seeds = append(seeds, a)
		cursor += 8
	}
	if p[1]&2 != 0 {
		if cursor+2 >= len(p) {
			return nil, mask, false
		}
		words := int(binary.LittleEndian.Uint16(p[cursor:]))
		cursor += 2
		if cursor+10*words >= len(p) {
			return nil, mask, false
		}
		for j := 0; j < words; j++ {
			index := int(binary.LittleEndian.Uint16(p[cursor:]))
			if index >= len(mask) {
				return nil, mask, false
			}
			mask[index] = binary.LittleEndian.Uint64(p[cursor+2:])
			cursor += 10
		}
	}
	if cursor >= len(p) || cursor+1+20*int(p[cursor]) != len(p) {
		return nil, mask, false
	}
	return seeds, mask, true
}

func groundSmokeMask() smokeMask {
	var mask smokeMask
	for z := 10; z < 16; z++ {
		for y := 6; y < 26; y++ {
			for x := 6; x < 26; x++ {
				mask.block(x, y, z)
			}
		}
	}
	return mask
}

// Only use native geometry from the same map and a nearby origin. The mask
// represents world geometry, not a movable mesh. Reproject blocked cells
// into the grid centred exactly on the CS:GO landing point, never replace
// the actual detonation coordinate. If there is no nearby sample, report
// the generic ground approximation instead of claiming exact geometry.
func localSmokeMask(origin [3]float32, starts []nativeSmoke) (smokeMask, []smokeGridPoint, bool) {
	best := float64(128 * 128)
	var bestTrack *nativeSmoke
	var bestMask smokeMask
	var bestSeeds []smokeGridPoint
	for i := range starts {
		s := &starts[i]
		if len(s.frames) == 0 {
			continue
		}
		dx, dy, dz := float64(s.origin[0]-origin[0]), float64(s.origin[1]-origin[1]), float64(s.origin[2]-origin[2])
		d := dx*dx + dy*dy + dz*dz
		if math.Abs(dz) > 40 || d > best {
			continue
		}
		seeds, mask, ok := parseSmokeInitial(s.frames[0].voxels)
		if !ok {
			continue
		}
		best, bestTrack, bestMask, bestSeeds = d, s, mask, seeds
	}
	if bestTrack == nil {
		return groundSmokeMask(), nil, false
	}
	var shift smokeGridPoint
	for axis := 0; axis < 3; axis++ {
		shift[axis] = int(math.Round(float64(bestTrack.origin[axis]-origin[axis]) / 20))
	}
	var mask smokeMask
	for word, bits := range bestMask {
		for bit := 0; bits != 0 && bit < 64; bit++ {
			if bits&1 != 0 {
				p := smokeMortonPoint(word*64 + bit)
				mask.block(p[0]+shift[0], p[1]+shift[1], p[2]+shift[2])
			}
			bits >>= 1
		}
	}
	// Native seeds are only reusable for a very close landing point. More
	// distant samples supply local collision information, not another cloud.
	var seeds []smokeGridPoint
	if best <= 24*24 {
		for _, p := range bestSeeds {
			seeds = append(seeds, smokeGridPoint{p[0] + shift[0], p[1] + shift[1], p[2] + shift[2]})
		}
	}
	return mask, seeds, true
}

func smokeSeedCells(mask smokeMask, hints []smokeGridPoint) []smokeGridPoint {
	// Find a connected neighbourhood around the detonation so new seeds
	// don't start across a sampled wall or inside a sampled obstacle.
	centre := smokeGridPoint{16, 16, 16}
	start := centre
	best := 1000000
	for z := 14; z <= 20; z++ {
		for y := 13; y <= 19; y++ {
			for x := 13; x <= 19; x++ {
				d := (x-16)*(x-16) + (y-16)*(y-16) + (z-16)*(z-16)
				if d < best && !mask.blocked(x, y, z) {
					best = d
					start = smokeGridPoint{x, y, z}
				}
			}
		}
	}
	if best == 1000000 {
		return nil
	}
	seen := map[smokeGridPoint]bool{start: true}
	queue := []smokeGridPoint{start}
	directions := []smokeGridPoint{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for _, d := range directions {
			a := smokeGridPoint{p[0] + d[0], p[1] + d[1], p[2] + d[2]}
			if a[0] < 9 || a[0] > 23 || a[1] < 9 || a[1] > 23 || a[2] < 11 || a[2] > 24 || seen[a] || mask.blocked(a[0], a[1], a[2]) {
				continue
			}
			seen[a] = true
			queue = append(queue, a)
		}
	}
	var seeds []smokeGridPoint
	used := map[smokeGridPoint]bool{}
	add := func(p smokeGridPoint) {
		if seen[p] && !used[p] && len(seeds) < 48 {
			seeds = append(seeds, p)
			used[p] = true
		}
	}
	for _, p := range hints {
		add(p)
	}
	// Similar spacing to a native 32^3 grid, with a compact rising cloud.
	for z := 16; z <= 20; z += 2 {
		radius := 4
		if z == 20 {
			radius = 2
		}
		for y := -radius; y <= radius; y += 2 {
			for x := -radius; x <= radius; x += 2 {
				if x*x+y*y <= radius*radius {
					add(smokeGridPoint{16 + x, 16 + y, z})
				}
			}
		}
	}
	add(start)
	return seeds
}

func createSmokeInitial(mask smokeMask, seeds []smokeGridPoint, limit int) []byte {
	payload := []byte{0, 3, byte(len(seeds))}
	for _, p := range seeds {
		payload = append(payload, byte(p[0]), byte(p[1]), byte(p[2]), 5, 0, 0, 0, 0)
	}
	var words []int
	for index, bits := range mask {
		if bits != 0 {
			words = append(words, index)
		}
	}
	// Keep the nearest mask words if the 3072-byte journal must reserve
	// space for all subsequent heartbeat records.
	distance := func(index int) int {
		p := smokeMortonPoint(index * 64)
		x, y, z := p[0]+2-16, p[1]+2-16, p[2]+2-16
		return x*x + y*y + z*z
	}
	sort.SliceStable(words, func(i, j int) bool { return distance(words[i]) < distance(words[j]) })
	words = words[:min(len(words), max(0, (limit-len(payload)-3)/10))]
	sort.Ints(words)
	payload = binary.LittleEndian.AppendUint16(payload, uint16(len(words)))
	for _, index := range words {
		payload = binary.LittleEndian.AppendUint16(payload, uint16(index))
		payload = binary.LittleEndian.AppendUint64(payload, mask[index])
	}
	return append(payload, 0)
}

func syntheticSmokeJournal(origin [3]float32, ticks uint32) *nativeSmoke {
	s, _ := locationSmokeJournal(origin, ticks, nil)
	return s
}

func locationSmokeJournal(origin [3]float32, ticks uint32, starts []nativeSmoke) (*nativeSmoke, bool) {
	if ticks == 0 {
		ticks = defaultSmokeTicks
	}
	ticks = min(ticks, maxSmokeTicks)
	s := &nativeSmoke{origin: origin, capacity: syntheticSmokeCapacity}
	mask, hints, local := localSmokeMask(origin, starts)
	seeds := smokeSeedCells(mask, hints)
	if len(seeds) == 0 {
		mask = groundSmokeMask()
		seeds = smokeSeedCells(mask, nil)
		local = false
	}
	records := int((ticks + smokeStepTicks - 1) / smokeStepTicks)
	payload := createSmokeInitial(mask, seeds, syntheticSmokeCapacity-4-7*(records-1))
	stopAt := ticks * 85 / 100
	data := make([]byte, 0, syntheticSmokeCapacity)
	for elapsed := uint32(0); elapsed < ticks; elapsed += smokeStepTicks {
		seq := uint16(elapsed / smokeStepTicks)
		framePayload := []byte{0, 0, 0}
		if seq == 0 {
			framePayload = payload
		} else if elapsed >= stopAt {
			framePayload[0] = 1
		}
		if len(data)+4+len(framePayload) > s.capacity {
			break
		}
		data = appendJournalRecord(data, seq, framePayload)
		s.frames = append(s.frames, nativeSmokeFrame{elapsed: elapsed, update: int32(seq) + 1, voxels: data[:len(data):len(data)]})
	}
	return s, local
}

// Match each detonation to its recorded expiry at 64 Hz. A new round or
// re-used source entity ID ends the previous lifetime.
func prepareSmokeLifetimes(frames []tickFrame) {
	type start struct{ frame, event int }
	active := make(map[int]start)
	lastRound := 0
	finish := func(id, end int) {
		if s, ok := active[id]; ok {
			duration := end - s.frame
			if duration > 0 && duration <= maxSmokeTicks {
				frames[s.frame].detonations[s.event].duration = uint32(duration)
			}
			delete(active, id)
		}
	}
	for i := range frames {
		frame := &frames[i]
		if i > 0 && frame.roundNum != lastRound {
			for id := range active {
				finish(id, i)
			}
		}
		lastRound = frame.roundNum
		for _, id := range frame.smokeExpired {
			finish(id, i)
		}
		for j := range frame.detonations {
			e := &frame.detonations[j]
			if e.class != "CSmokeGrenadeProjectile" {
				continue
			}
			finish(e.id, i)
			e.duration = defaultSmokeTicks
			active[e.id] = start{i, j}
		}
	}
}

func (replay *grenadeReplay) smokeReport() string {
	return fmt.Sprintf("[SMOKE] native=%d reconstructed=%d local_geometry=%d unsupported=%d expired=%d", replay.nativeCount, replay.syntheticCount, replay.geometryCount, replay.unsupportedCount, replay.expiredCount)
}
