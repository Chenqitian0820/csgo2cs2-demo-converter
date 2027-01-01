package main

import "math"

const (
	animInspect      uint32 = 1000
	animInspectEnd   uint32 = 1001
	animIdle         uint32 = 50
	animReload       uint32 = 800
	animReloadInsert uint32 = 801
)

// Use replicated look-at-weapon edges, including when moving or frozen.
// Synthetic inspection is an opt-in fallback for recordings without that prop.
type inspectState struct {
	handle                      uint32
	looking, active, reloading  bool
	next, syntheticEnd, exitEnd uint32
	clip                        int
}

func (s *inspectState) step(ps playerSnap, handle, tick uint32, mode string, slot int, changedRound, frozen, attack bool) uint32 {
	if !ps.valid || !ps.alive || handle == cs2InvalidHandle || handle == 0 || ps.weaponDef == 49 {
		*s = inspectState{}
		return 0
	}
	changed := s.handle != handle
	if changed {
		*s = inspectState{handle: handle, next: tick + 64*uint32(4+slot%4), clip: ps.weaponClip}
	}
	rising := ps.looking && !s.looking
	wasReload := s.reloading
	loaded := ps.weaponClip > s.clip
	s.looking, s.reloading, s.clip = ps.looking, ps.reloading, ps.weaponClip
	if attack {
		s.active = false
		s.exitEnd = 0
		s.next = tick + 3*64
		return 0 // the shot or knife op owns this tick
	}
	if ps.reloading {
		s.active = false
		s.exitEnd = 0
		s.next = tick + 3*64
		if !wasReload {
			return animReload
		}
		if loaded {
			return animReloadInsert
		}
		return 0
	}
	if changedRound || ps.scoped || ps.defusing {
		needIdle := s.active || s.exitEnd != 0 || wasReload
		s.active = false
		s.exitEnd = 0
		s.next = tick + 3*64
		if needIdle && !changed {
			return animIdle
		}
		return 0
	}
	canFake := !ps.hasLook && (mode == "all" || mode == "knife" && ps.weaponClass == "CKnife") &&
		ps.weaponDef != 31 && !(ps.weaponDef >= 43 && ps.weaponDef <= 48)
	if canFake && frozen {
		s.next = tick + 4*64
	}
	fake := canFake && !frozen && !ps.airborne && math.Hypot(float64(ps.vx), float64(ps.vy)) < 20 && tick >= s.next
	if !s.active && ((rising && mode != "none") || fake) {
		s.active = true
		s.exitEnd = 0
		s.syntheticEnd = 0
		if fake {
			s.syntheticEnd = tick + 3*64
		}
		return animInspect
	}
	if s.active && ((s.syntheticEnd != 0 && (frozen || tick >= s.syntheticEnd)) || s.syntheticEnd == 0 && !ps.looking) {
		s.active = false
		s.next = tick + 64*uint32(15+slot%5)
		// Native 14202 recordings exit via 1001. Let the outro play unless
		// the next shot, reload, inspection or switch supersedes it.
		s.exitEnd = tick + 3*64
		if ps.weaponClass == "CKnife" {
			s.exitEnd = tick + 72
		}
		return animInspectEnd
	}
	if wasReload || s.exitEnd != 0 && tick >= s.exitEnd {
		s.exitEnd = 0
		return animIdle
	}
	return 0
}

func (tf *tickFrame) attackAt(slot int, w weaponSnap) bool {
	for _, b := range tf.bullets {
		if b.slot == slot && b.weaponIndex == w.weaponIndex && b.weaponSerial == w.weaponSerial {
			return true
		}
	}
	for _, a := range tf.knifeAttacks {
		if a.slot == slot && a.weaponIndex == w.weaponIndex && a.weaponSerial == w.weaponSerial {
			return true
		}
	}
	return w.grenade.animation() != 0
}
