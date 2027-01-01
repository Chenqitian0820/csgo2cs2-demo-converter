package main

import (
	"math"
	"os"
	"slices"
	"testing"
)

func TestClockOffset(t *testing.T) {
	// Actual fixture: server tick 13380, demo tick 2009 (128 Hz).
	c := sourceClock{origin: float64(13380-2009) / 128, synced: true}
	if got := c.relative(110.625); got != 21.796875 {
		t.Fatalf("round origin: %v", got)
	}
	frames := []tickFrame{{freeze: true, roundNum: 1, clock: ruleClock{hasStart: true, start: 4}}, {roundNum: 1, clock: ruleClock{hasStart: true, start: 4}}, {roundNum: 2, freeze: true}, {roundNum: 2, freeze: false}}
	fixClock(frames)
	if frames[0].clock.start != 4 || frames[1].clock.start != 4 || frames[2].clock.start != 3.0/64 || frames[3].clock.start != 3.0/64 {
		t.Fatal(frames[0].clock, frames[2].clock)
	}
}
func TestGrenadeStacks(t *testing.T) {
	p := playerSnap{valid: true, alive: true, weaponSnap: weaponSnap{weaponDef: 43, stack: 2}, inventory: []weaponSnap{{weaponDef: 43, stack: 2}, {weaponDef: 44, stack: 1}, {weaponDef: 45, stack: 1}, {weaponDef: 48, stack: 1}}}
	if p.ammo() != (utilityAmmo{1, 2, 1, 1, 0}) {
		t.Fatal(p.ammo())
	}
	p.alive = false
	if p.ammo() != (utilityAmmo{}) {
		t.Fatal("dead pawn retains grenade ammo")
	}
}
func TestRecordedInspectTransitions(t *testing.T) {
	p := playerSnap{valid: true, alive: true, hasLook: true, looking: true, weaponSnap: weaponSnap{weaponClass: "CKnife", weaponDef: 515}}
	s := inspectState{}
	if a := s.step(p, 123, 128, "off", 0, false, true, false); a != animInspect {
		t.Fatal(a)
	}
	if a := s.step(p, 123, 129, "off", 0, false, false, false); a != 0 {
		t.Fatal(a)
	}
	p.looking = false
	if a := s.step(p, 123, 130, "off", 0, false, false, false); a != animInspectEnd {
		t.Fatal(a)
	}
	p.looking = true
	if a := s.step(p, 123, 150, "off", 0, false, false, true); a != 0 || s.active {
		t.Fatal("attack interrupted inspect", a)
	}
	p.hasLook = false
	p.looking = false
	if a := s.step(p, 124, 2000, "off", 0, false, false, false); a != 0 {
		t.Fatal("unexpected synthetic inspect", a)
	}
	if a := s.step(p, 124, 3000, "off", 0, false, false, false); a != 0 {
		t.Fatal(a)
	}
	if a := s.step(p, 124, 3001, "knife", 0, false, false, false); a != animInspect {
		t.Fatal(a)
	}
}
func TestSkinPartialAttributes(t *testing.T) {
	bits := math.Float32bits(float32(217))
	orig := weaponItem{weaponItemIdentity: weaponItemIdentity{paintKit: 217, seed: 7, wear: .18}, attributes: []weaponAttribute{{definition: 6, raw: bits, initial: bits}, {definition: 80, raw: 1234}}}
	n := orig.normalized()
	if n.recordedPaintKit() != 217 || len(n.attributes) != 4 || len(orig.attributes) != 2 {
		t.Fatal(n)
	}
	if n.attributes[1].raw != 1234 || n.attributes[3].raw != math.Float32bits(.18) {
		t.Fatal(n.attributes)
	}
	app := fallbackAppearance()
	if len(app.models) < 40 || len(app.legacyPaintKits) < 500 || recordedWeaponMesh(7, weaponItem{weaponItemIdentity: weaponItemIdentity{paintKit: 5}}, app) != 2 {
		t.Fatal("fallback catalogue missing")
	}
	if !slices.ContainsFunc(n.attributes, func(a weaponAttribute) bool { return a.definition == 7 }) {
		t.Fatal("seed missing")
	}
}
func TestTargetAppearance(t *testing.T) {
	path := os.Getenv("CSGO2_TEST_ITEMS")
	if path == "" {
		t.Skip("set CSGO2_TEST_ITEMS to a target items_game.txt")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	a, e := parseWeaponAppearance(b)
	if e != nil || len(a.models) < 40 || len(a.legacyPaintKits) < 500 {
		t.Fatalf("models=%d kits=%d err=%v", len(a.models), len(a.legacyPaintKits), e)
	}
}
