package main

import (
	"bufio"
	"fmt"
	"os"
	"testing"

	dem5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs"
	events5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/events"
)

func TestSilencerSourceState(t *testing.T) {
	for _, def := range []int{60, 61} {
		for _, tc := range []struct {
			on, hasOn bool
			mode      uint32
			hasMode   bool
			want      weaponSilencerState
		}{
			{true, true, 1, true, weaponSilencerState{true, 1}},
			{false, true, 0, true, weaponSilencerState{false, 0}},
			{false, true, 1, true, weaponSilencerState{false, 1}},
			{false, false, 0, false, weaponSilencerState{true, 1}},
			{false, false, 0, true, weaponSilencerState{false, 0}},
			{false, false, 1, true, weaponSilencerState{true, 1}},
			{false, true, 0, false, weaponSilencerState{false, 0}},
			{true, true, 0, false, weaponSilencerState{true, 1}},
		} {
			if got := silencerFromSource(def, tc.on, tc.hasOn, tc.mode, tc.hasMode); got != tc.want {
				t.Errorf("def=%d case=%+v got=%+v", def, tc, got)
			}
		}
	}
	for _, def := range []int{16, 32, 33} {
		if got := silencerFromSource(def, true, true, 1, true); got != (weaponSilencerState{}) {
			t.Fatalf("non-S sibling inherited silencer: %d", def)
		}
	}
	if got := silencerFromSource(23, false, false, 0, false); got != (weaponSilencerState{}) {
		t.Fatal("MP5-SD must not synthesize a removable silencer")
	}
	app := fallbackAppearance()
	for def, cls := range map[int]string{23: "CWeaponMP7", 33: "CWeaponMP7", 16: "CWeaponM4A1", 60: "CWeaponM4A1", 61: "CWeaponHKP2000", 32: "CWeaponHKP2000"} {
		if app.models[def] == "" || weaponModel(cls, def) != app.models[def] {
			t.Fatalf("missing or incorrect shared-class fallback model %d", def)
		}
	}
	if app.models[23] == app.models[33] || app.models[60] == app.models[16] || app.models[61] == app.models[32] {
		t.Fatal("shared class must not imply a shared model")
	}
}

func TestSilencerDeltaAndKeyframe(t *testing.T) {
	cls := "CWeaponM4A1"
	ser := &serSpec{name: cls, byName: map[string]int{"m_bSilencerOn": 0, "m_weaponMode": 1}, fields: []*fieldSpec{
		{name: "m_bSilencerOn", baseType: "bool"},
		{name: "m_weaponMode", baseType: "CSWeaponMode"},
	}}
	ds := &donorSchema{latestSer: map[string]*serSpec{cls: ser}}
	seek := newSeekState()
	var prior weaponSilencerState
	for i, state := range []weaponSilencerState{{true, 1}, {false, 0}, {true, 1}, {true, 1}, {false, 0}} {
		created := i == 0 || i == 4
		def := 60
		if i == 4 {
			def = 16
		}
		updates := appendWeaponSilencer(nil, ds, cls, def, state, prior, created)
		if i == 3 {
			if len(updates) != 0 {
				t.Fatal("redundant writes")
			}
			continue
		}
		if len(updates) != 2 {
			t.Fatalf("missing silencer update at %d", i)
		}
		var cmd uint32
		if created {
			cmd = 2
		}
		if i == 4 {
			if err := seek.apply([]entityOp{{index: 500, cmd: 3}}); err != nil {
				t.Fatal(err)
			}
		}
		if err := seek.apply([]entityOp{{index: 500, cmd: cmd, classID: 8, serial: 3, updates: updates}}); err != nil {
			t.Fatal(err)
		}
		full := seek.fullOps()
		if len(full) != 1 || len(full[0].updates) != 2 {
			t.Fatalf("keyframe lost silencer fields at %d: %+v", i, full)
		}
		byName := map[string]any{}
		for _, update := range full[0].updates {
			byName[update.spec.name] = update.val
		}
		if byName["m_bSilencerOn"] != state.on || byName["m_weaponMode"] != state.mode {
			t.Fatalf("keyframe lost silencer state at %d: %+v", i, full)
		}
		prior = state
	}
	a := droppedWeapon{index: 500, definition: 60, silencer: weaponSilencerState{true, 1}}
	b := a
	b.silencer = weaponSilencerState{}
	if a.equal(b) {
		t.Fatal("dropped weapon elides silencer delta")
	}
}

// Compare recorded weapon identities and their state on every output frame,
// including held/inactive, dropped and re-acquired entities. The parser
// applies the actual CS2 packet fields, not the converter's own logs.
func TestSilencerSourceRoundTrip(t *testing.T) {
	source, donor, output := os.Getenv("CSGO2_TEST_SILENCER_SOURCE"), os.Getenv("CSGO2_TEST_SILENCER_DONOR"), os.Getenv("CSGO2_TEST_SILENCER_OUTPUT")
	if source == "" || donor == "" || output == "" {
		t.Skip("set silencer source, donor and output paths")
	}
	var start, end int
	fmt.Sscanf(os.Getenv("CSGO2_TEST_SILENCER_ROUNDS"), "%d:%d", &start, &end)
	ds, err := loadDonorSchema(donor)
	if err != nil {
		t.Fatal(err)
	}
	_, frames, err := parseCsgoDemo(source, ds, start, end)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p := dem5.NewParser(bufio.NewReader(f))
	defer p.Close()
	type sampleKey struct {
		def  int
		role string
	}
	count := map[sampleKey]int{}
	identities := map[[3]int]bool{}
	mismatches := 0
	checkedFrames := map[int]bool{}
	app := fallbackAppearance()
	p.RegisterEventHandler(func(events5.FrameDone) {
		i := p.GameState().IngameTick() - 1
		if i < 0 || i >= len(frames) {
			return
		}
		if checkedFrames[i] {
			return
		}
		checkedFrames[i] = true
		entities := p.GameState().Entities()
		owned := map[int32]bool{}
		check := func(index, serial int32, def int, state weaponSilencerState, role string) {
			if !tracksSilencer(def) || index == 0 {
				return
			}
			count[sampleKey{def, role}]++
			identities[[3]int{int(index), int(serial), def}] = true
			e := entities[int(index)]
			report := func(msg string) {
				mismatches++
				if mismatches <= 12 {
					t.Errorf("tick=%d def=%d index=%d role=%s: %s", i, def, index, role, msg)
				}
			}
			if e == nil || e.SerialNum() != int(serial) {
				report("missing entity or wrong serial")
				return
			}
			value := func(key string) any { v, _ := e.PropertyValue(key); return v.Any }
			if int(toUint64(value("m_iItemDefinitionIndex"))) != def {
				report("wrong definition")
			}
			on, ok := value("m_bSilencerOn").(bool)
			mode := value("m_weaponMode")
			if !ok || on != state.on || mode == nil || toUint64(mode) != uint64(state.mode) {
				report(fmt.Sprintf("silencer=%v mode=%v want=%+v", on, mode, state))
			}
			if model := app.models[def]; model != "" && toUint64(value("CBodyComponent.m_hModel")) != resourceID(model) {
				report("wrong model")
			}
		}
		for _, pl := range frames[i].players {
			if !pl.alive {
				continue
			}
			s := pl.weaponSnap
			owned[s.weaponIndex] = true
			check(s.weaponIndex, s.weaponSerial, s.weaponDef, s.silencer, "active")
			for _, w := range pl.inventory {
				owned[w.weaponIndex] = true
				check(w.weaponIndex, w.weaponSerial, w.weaponDef, w.silencer, "held")
			}
		}
		for _, w := range frames[i].droppedWeapons {
			if !owned[w.index] {
				check(w.index, w.serial, w.definition, w.silencer, "dropped")
			}
		}
	})
	if err = p.ParseToEnd(); err != nil {
		t.Fatal(err)
	}
	if len(checkedFrames) != len(frames) {
		t.Errorf("frame count got %d want %d", len(checkedFrames), len(frames))
	}
	if mismatches > 0 {
		t.Errorf("%d mismatches", mismatches)
	}
	if len(identities) == 0 {
		t.Fatal("no tracked weapons")
	}
	t.Logf("checked %d frames, %d unique recorded weapons: %v", len(checkedFrames), len(identities), count)
}
