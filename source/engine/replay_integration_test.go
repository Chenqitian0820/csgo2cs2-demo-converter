package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"testing"

	dem5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs"
	events5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/events"
	st5 "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/sendtables"
)

// Run against a converted fixture. This checks the native network properties
// (rather than trusting the converter's trace or relying only on parse success).
func TestOutputHUD(t *testing.T) {
	path := os.Getenv("CSGO2_TEST_OUTPUT")
	if path == "" {
		t.Skip("set CSGO2_TEST_OUTPUT to a converted fixture")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	p := dem5.NewParser(bufio.NewReader(f))
	defer p.Close()
	var samples, grenades, doubles, painted, inspect, plant int
	var samplesWithClock int
	value := func(e st5.Entity, key string) any {
		if e == nil {
			return nil
		}
		v, _ := e.PropertyValue(key)
		return v.Any
	}
	number := func(v any) int64 {
		switch n := v.(type) {
		case int32:
			return int64(n)
		case uint64:
			return int64(n)
		case uint32:
			return int64(n)
		case int64:
			return n
		case int:
			return int64(n)
		}
		return -1
	}
	p.RegisterEventHandler(func(events5.FrameDone) {
		if p.CurrentFrame()%16 != 0 {
			return
		}
		gs := p.GameState()
		if gr := gs.Rules().Entity(); gr != nil {
			if x, ok := value(gr, "m_pGameRules.m_fRoundStartTime").(float32); ok && !math.IsNaN(float64(x)) {
				samplesWithClock++
			}
		}
		for _, pl := range gs.Participants().Playing() {
			pawn := pl.PlayerPawnEntity()
			if pawn == nil || !pl.IsAlive() {
				continue
			}
			arr, ok := value(pawn, "m_pWeaponServices.m_hMyWeapons").([]any)
			if !ok {
				continue
			}
			samples++
			seen := map[uint64]bool{}
			var expected [5]bool
			for i := range arr {
				h := uint64(number(value(pawn, fmt.Sprintf("m_pWeaponServices.m_hMyWeapons.%04d", i))))
				idx := int(h & 0x3fff)
				we := gs.Entities()[idx]
				if we == nil || h>>14 != uint64(we.SerialNum()) {
					t.Errorf("frame %d slot %d invalid handle %#x", p.CurrentFrame(), i, h)
					return
				}
				if seen[h] {
					t.Errorf("duplicate weapon %#x", h)
					return
				}
				seen[h] = true
				owner := number(value(we, "m_hOwnerEntity"))
				if uint64(owner) != uint64(pawn.ID())|uint64(pawn.SerialNum())<<14 {
					t.Errorf("wrong owner at tick %d", gs.IngameTick())
					return
				}
				def := number(value(we, "m_iItemDefinitionIndex"))
				switch def {
				case 44:
					expected[0] = true
				case 43:
					expected[1] = true
				case 45:
					expected[2] = true
				case 46, 48:
					expected[3] = true
				case 47:
					expected[4] = true
				case 49:
					if pl.Team != 2 {
						t.Error("C4 belongs to CT")
					}
				}
				if number(value(we, "m_iWeaponGameplayAnimState")) == 1000 {
					inspect++
				}
				if number(value(we, "m_Attributes.0000.m_iAttributeDefinitionIndex")) == 6 {
					if kit, ok := value(we, "m_Attributes.0000.m_iRawValue32").(float32); ok && kit > 0 {
						painted++
					}
				}
			}
			for i, held := range expected {
				count := number(value(pawn, fmt.Sprintf("m_pWeaponServices.m_iAmmo.%04d", 13+i)))
				// The last thrown grenade may briefly remain the active entity with zero ammo.
				if count < 0 || count > 1 && i != 1 || count > 2 || count > 0 && !held {
					t.Errorf("tick %d utility slot %d: count %d held %v", gs.IngameTick(), i, count, held)
					return
				}
				if count > 0 {
					grenades++
				}
				if i == 1 && count == 2 {
					doubles++
				}
			}
		}
		for _, en := range gs.Entities() {
			if en.ServerClass().Name() == "CPlantedC4" && value(en, "m_bBombTicking") == true {
				if x, ok := value(en, "m_flC4Blow").(float32); ok && x > 0 {
					plant++
				}
			}
		}
	})
	if e := p.ParseToEnd(); e != nil {
		t.Fatal(e)
	}
	t.Logf("player samples=%d grenade samples=%d two-flash samples=%d painted samples=%d inspect samples=%d planted C4 samples=%d clock samples=%d", samples, grenades, doubles, painted, inspect, plant, samplesWithClock)
	if samples == 0 || grenades == 0 || doubles == 0 || painted == 0 || inspect == 0 || plant == 0 || samplesWithClock == 0 {
		t.Fatal("fixture did not cover all required HUD cases")
	}
}
