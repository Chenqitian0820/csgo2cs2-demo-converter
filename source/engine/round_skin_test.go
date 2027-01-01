package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"

	dem3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs"
	e3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/events"
	dem5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs"
	e5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/events"
	st5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/sendtables"
)

// These tokens were independently read from the native 14202 Dust2 fixture.
func TestNativeSubclassTokens(t *testing.T) {
	known := map[int]uint32{1: 414366524, 2: 3550220309, 4: 98972058, 7: 2798392524, 8: 3517283533, 9: 1995180608, 13: 345071399, 16: 2981890150, 17: 4033369073, 19: 981984602, 23: 1805382113, 25: 79686164, 26: 2451089506, 28: 1823994693, 30: 2849269147, 31: 913676746, 33: 1998270339, 34: 3199405242, 36: 107236947, 40: 2558296035, 42: 2923023425, 43: 2782030765, 44: 2390751029, 45: 2134579667, 46: 1390060207, 47: 4233376947, 48: 2029080828, 49: 607962374, 59: 609768950, 60: 4200321907, 61: 3036163080, 514: 2152209780}
	for def, want := range known {
		if got := weaponSubclassID(def); got != want {
			t.Errorf("def %d subclass %d, want %d", def, got, want)
		}
	}
}

func TestRoundPresentation(t *testing.T) {
	ev := func(n string, k map[string]any) capturedEvent { return capturedEvent{name: n, keys: k} }
	players := [10]playerSnap{{valid: true, team: 2}, {valid: true, team: 3}}
	frames := []tickFrame{
		{roundNum: 1, freeze: true, players: players, events: []capturedEvent{ev("round_start", nil)}},
		{roundNum: 1, players: players, events: []capturedEvent{ev("player_death", map[string]any{"attacker": int32(0), "userid": int32(1)})}},
		{roundNum: 1, players: players, events: []capturedEvent{ev("round_mvp", map[string]any{"userid": int32(0), "reason": int32(1)}), ev("round_end", map[string]any{"winner": int32(2), "reason": int32(9), "message": "#SFUI_Notice_Terrorists_Win"})}},
		{roundNum: 1, players: players},
		{roundNum: 2, freeze: true, players: players, events: []capturedEvent{ev("round_start", nil)}},
	}
	fixRoundPresentation(frames, nil, false)
	if h := frames[2].roundHUD; h.startCount != 1 || h.endCount != 1 || h.winStatus != 2 || h.winReason != 9 || h.factValue != 1 || h.factSlot != 0 {
		t.Fatal(h)
	}
	if h := frames[4].roundHUD; h.startCount != 2 || h.endCount != 1 || h.winReason != 0 || h.winStatus != 0 {
		t.Fatal(h)
	}
	if len(frames[2].events) != 2 || frames[2].events[1].name != "round_mvp" || roundKey(frames[2].events[1], "value") != 1 {
		t.Fatal(frames[2].events)
	}
	if frames[3].roundHUD != frames[2].roundHUD {
		t.Fatal("result must persist")
	}
}

func TestOldIntegerPaintKit(t *testing.T) {
	item := weaponItem{attributes: []weaponAttribute{{definition: 6, raw: 302, initial: 302}, {definition: 7, raw: math.Float32bits(333.75)}, {definition: 8, raw: math.Float32bits(.12)}}}
	got := item.normalized()
	if got.recordedPaintKit() != 302 || got.attributes[0].raw != math.Float32bits(302) || got.attributes[1].raw != item.attributes[1].raw || item.attributes[0].raw != 302 {
		t.Fatal(got)
	}
}

type paintSignature struct {
	def             int
	kit, seed, wear uint32
}

func sourcePaintSignature(def int, item weaponItem) (paintSignature, bool) {
	s := paintSignature{def: def}
	var seen [3]bool
	for _, a := range item.attributes {
		if a.definition >= 6 && a.definition <= 8 {
			seen[a.definition-6] = true
			switch a.definition {
			case 6:
				s.kit = a.raw
			case 7:
				s.seed = a.raw
			case 8:
				s.wear = a.raw
			}
		}
	}
	return s, seen[0] && seen[1] && seen[2] && validPaint(s.kit) > 0
}
func TestSourceRoundSkinRoundTrip(t *testing.T) {
	source, output := os.Getenv("CSGO2_TEST_SOURCE"), os.Getenv("CSGO2_TEST_OUTPUT")
	if source == "" || output == "" {
		t.Skip("set CSGO2_TEST_SOURCE and CSGO2_TEST_OUTPUT (first four rounds)")
	}
	f, err := os.Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	p := dem3.NewParser(bufio.NewReader(f))
	defer p.Close()
	if _, err = p.ParseHeader(); err != nil {
		t.Fatal(err)
	}
	expected := map[uint64]map[paintSignature]bool{}
	type mvp struct {
		name   string
		reason int
	}
	var want, got []mvp
	var wantWinners, gotWinners []int
	round := 0
	p.RegisterEventHandler(func(e e3.RoundStart) { round++ })
	p.RegisterEventHandler(func(e e3.RoundMVPAnnouncement) {
		if round >= 1 && round <= 4 && e.Player != nil {
			want = append(want, mvp{e.Player.Name, int(e.Reason)})
		}
	})
	p.RegisterEventHandler(func(e e3.RoundEnd) {
		if round >= 1 && round <= 4 && (int(e.Winner) == 2 || int(e.Winner) == 3) {
			wantWinners = append(wantWinners, int(e.Winner))
		}
	})
	cache := make(itemCache)
	p.RegisterEventHandler(func(e3.FrameDone) {
		if round < 1 || round > 4 || p.CurrentFrame()%8 != 0 {
			return
		}
		for _, w := range p.GameState().Weapons() {
			if w.Entity == nil {
				continue
			}
			item := readWeaponItem(w.Entity, cache)
			id := uint64(item.itemHigh)<<32 | uint64(item.itemLow)
			if id == 0 {
				continue
			}
			sig, ok := sourcePaintSignature(sourceItemDefinition(w.Entity), item)
			if !ok {
				continue
			}
			if expected[id] == nil {
				expected[id] = map[paintSignature]bool{}
			}
			expected[id][sig] = true
		}
	})
	for round <= 4 {
		ok, e := p.ParseNextFrame()
		if e != nil {
			t.Fatal(e)
		}
		if !ok {
			break
		}
	}
	of, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer of.Close()
	po := dem5.NewParser(bufio.NewReader(of))
	defer po.Close()
	po.RegisterEventHandler(func(e e5.RoundMVPAnnouncement) {
		if e.Player == nil {
			t.Error("MVP lacks mapped player")
			return
		}
		got = append(got, mvp{e.Player.Name, int(e.Reason)})
	})
	po.RegisterEventHandler(func(e e5.RoundEnd) {
		if int(e.Winner) == 2 || int(e.Winner) == 3 {
			gotWinners = append(gotWinners, int(e.Winner))
		}
	})
	value := func(e st5.Entity, k string) any { v, _ := e.PropertyValue(k); return v.Any }
	number := func(e st5.Entity, k string) uint64 { return toUint64(value(e, k)) }
	matches := map[uint64]bool{}
	tested := map[int]bool{}
	samples := 0
	po.RegisterEventHandler(func(e5.FrameDone) {
		if po.CurrentFrame()%16 != 0 {
			return
		}
		for _, e := range po.GameState().Entities() {
			def := int(number(e, "m_iItemDefinitionIndex"))
			if _, ok := weaponDefinitionNames[def]; !ok {
				continue
			}
			if e.ServerClass().Name() == "CPlantedC4" {
				continue
			}
			if got := number(e, "m_nSubclassID"); got != uint64(weaponSubclassID(def)) {
				t.Errorf("subclass def %d: %d", def, got)
				return
			}
			if got := number(e, "m_hOuter"); got != uint64(makeEHandle(int32(e.ID()), int32(e.SerialNum()))) {
				t.Errorf("item owner link def %d: %d", def, got)
				return
			}
			tested[def] = true
			id := number(e, "m_iItemIDHigh")<<32 | number(e, "m_iItemIDLow")
			wanted := expected[id]
			if len(wanted) == 0 {
				continue
			}
			sig := paintSignature{def: def}
			var seen [3]bool
			for i := 0; i < 32; i++ {
				prefix := fmt.Sprintf("m_Attributes.%04d.", i)
				n := number(e, prefix+"m_iAttributeDefinitionIndex")
				if n < 6 || n > 8 {
					continue
				}
				raw, ok := value(e, prefix+"m_iRawValue32").(float32)
				if !ok {
					continue
				}
				seen[n-6] = true
				switch n {
				case 6:
					sig.kit = math.Float32bits(raw)
				case 7:
					sig.seed = math.Float32bits(raw)
				case 8:
					sig.wear = math.Float32bits(raw)
				}
			}
			if seen[0] && seen[1] && seen[2] {
				if !wanted[sig] {
					t.Errorf("skin mismatch item %d definition %d: %#v", id, def, sig)
					return
				}
				matches[id] = true
				samples++
			}
		}
	})
	if err = po.ParseToEnd(); err != nil {
		t.Fatal(err)
	}
	if len(want) != 4 || !reflect.DeepEqual(want, got) {
		t.Errorf("MVP mismatch source=%v output=%v", want, got)
	}
	if len(wantWinners) != 4 || !reflect.DeepEqual(wantWinners, gotWinners) {
		t.Errorf("round winners mismatch source=%v output=%v", wantWinners, gotWinners)
	}
	if len(matches) < 10 || len(tested) < 10 || samples == 0 {
		t.Fatalf("insufficient skin coverage")
	}
	t.Logf("MVP=%v winner=%v unique painted items=%d matching skin samples=%d subclass types=%d", got, gotWinners, len(matches), samples, len(tested))
}

func TestMissingMVPPolicy(t *testing.T) {
	makeFrames := func() []tickFrame {
		players := [10]playerSnap{{valid: true, team: 2}, {valid: true, team: 3}}
		return []tickFrame{
			{roundNum: 1, players: players, events: []capturedEvent{{name: "round_start", keys: map[string]any{}}}},
			{roundNum: 1, players: players, events: []capturedEvent{{name: "bomb_planted", keys: map[string]any{"userid": int32(0)}}}},
			{roundNum: 1, players: players, events: []capturedEvent{{name: "round_end", keys: map[string]any{"winner": int32(2), "reason": int32(1)}}}},
		}
	}
	f := makeFrames()
	fixRoundPresentation(f, nil, true)
	if len(f[2].events) != 2 || f[2].events[1].name != "round_mvp" || eventSlot(f[2].events[1], "userid") != 0 || roundKey(f[2].events[1], "reason") != 2 {
		t.Fatal(f[2].events)
	}
	strict := makeFrames()
	fixRoundPresentation(strict, nil, false)
	if len(strict[2].events) != 1 || strict[2].roundHUD.endCount != 1 {
		t.Fatal(strict[2].events)
	}
}
