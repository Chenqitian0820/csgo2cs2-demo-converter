package main

import (
	"fmt"
	"slices"

	dem3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs"
	common3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/common"
	constants3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/constants"
	st3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/sendtables"
)

// Source 1 sends one handle for a stack of flashes. A handle can be recycled
// within one round. Read each raw slot, including its serial, in the original
// order instead of depending on the parser's ID-only inventory cache.
type sourceLoadout struct {
	player st3.Entity
	slots  []st3.Property
}

func (l *sourceLoadout) bind(ent st3.Entity) {
	if l.player == ent {
		return
	}
	l.player = ent
	l.slots = nil
	prefix := "m_hMyWeapons."
	if ent.Property(prefix+"000") == nil {
		prefix = "bcc_nonlocaldata." + prefix
	}
	for i := 0; i < 64; i++ {
		p := ent.Property(fmt.Sprintf("%s%03d", prefix, i))
		if p != nil {
			l.slots = append(l.slots, p)
		}
	}
}

func validSourceHandle(handle int, entity st3.Entity) bool {
	return entity != nil && handle&constants3.EntityHandleIndexMask == entity.ID() &&
		handle>>constants3.MaxEdictBits == entity.SerialNum()
}

func (l *sourceLoadout) capture(gs dem3.GameState, pl *common3.Player, classes map[string]int32, cache itemCache, planted bool) (*common3.Equipment, weaponSnap, []weaponSnap) {
	if !pl.IsAlive() {
		return nil, weaponSnap{}, nil
	}
	l.bind(pl.Entity)
	weapons := gs.Weapons()
	entities := gs.Entities()
	resolve := func(h int) *common3.Equipment {
		w := weapons[h&constants3.EntityHandleIndexMask]
		if w == nil || !validSourceHandle(h, w.Entity) || entities[w.Entity.ID()] != w.Entity {
			return nil
		}
		if owner, ok := w.Entity.PropertyValue("m_hOwnerEntity"); ok && owner.IntVal != 0 && !validSourceHandle(owner.IntVal, pl.Entity) {
			return nil
		}
		if w.Type == common3.EqBomb && (planted || pl.Team != common3.TeamTerrorists) {
			return nil
		}
		if w.Type == common3.EqUnknown {
			return nil
		}
		return w
	}
	activeHandle, _ := pl.Entity.PropertyValue("m_hActiveWeapon")
	active := resolve(activeHandle.IntVal)
	snap := func(w *common3.Equipment) weaponSnap {
		s := readWeaponSnap(w, pl.Team, classes, cache)
		if w.Class() == common3.EqClassGrenade {
			slot := w.AmmoType()
			if slot >= 0 && slot < len(pl.AmmoLeft) {
				count := pl.AmmoLeft[slot]
				cap := 1
				if s.weaponDef == 43 {
					cap = 2
				}
				s.stack = uint16(max(0, min(cap, count)))
				// A zero count means there is no grenade left in the stack.
				// Keep the active entity briefly during its release animation.
			}
		}
		return s
	}
	var held []weaponSnap
	var current weaponSnap
	if active != nil {
		current = snap(active)
		current.reloading = current.reloading || pl.IsReloading
	}
	add := func(w *common3.Equipment) {
		if w == nil || w == active {
			return
		}
		idx := 401 + int32(w.Entity.ID())
		for _, other := range held {
			if other.weaponIndex == idx {
				return
			}
		}
		s := snap(w)
		if s.weaponIndex != 0 && (w.Class() != common3.EqClassGrenade || s.stack > 0) {
			held = append(held, s)
		}
	}
	for _, slot := range l.slots {
		add(resolve(slot.Value().IntVal))
	}
	if len(l.slots) == 0 {
		for _, w := range pl.Inventory {
			if w != nil && w.Entity != nil {
				add(resolve(w.Entity.ID() | w.Entity.SerialNum()<<constants3.MaxEdictBits))
			}
		}
		slices.SortFunc(held, func(a, b weaponSnap) int { return int(a.weaponIndex - b.weaponIndex) })
	}
	return active, current, held
}

// The CS2 pawn's m_iAmmo indices differ from the Source 1 ammo indices.
// Molotov and incendiary share one slot. The grenade entity has no clip.
type utilityAmmo [5]uint16

func (a *utilityAmmo) add(w weaponSnap) {
	var slot int
	switch w.weaponDef {
	case 44:
		slot = 0
	case 43:
		slot = 1
	case 45:
		slot = 2
	case 46, 48:
		slot = 3
	case 47:
		slot = 4
	default:
		return
	}
	a[slot] = max(a[slot], w.stack)
}
func (ps *playerSnap) ammo() utilityAmmo {
	var a utilityAmmo
	if ps.alive && ps.valid {
		a.add(ps.weaponSnap)
		for _, w := range ps.inventory {
			a.add(w)
		}
	}
	return a
}

func indexedField(rf *resolvedField, i int) *resolvedField {
	if rf == nil {
		return nil
	}
	return &resolvedField{path: append(slices.Clone(rf.path), i), spec: rf.spec}
}

func appendHandles(updates *[]fieldUpdate, rf *resolvedField, handles []uint32) {
	if rf == nil {
		return
	}
	*updates = append(*updates, fieldUpdate{rf.path, rf.spec, uint32(len(handles))})
	for i, h := range handles {
		*updates = append(*updates, fieldUpdate{append(slices.Clone(rf.path), i), &fieldSpec{baseType: "CHandle"}, h})
	}
}

func (tf *tickFrame) roster(team int) (controllers, pawns []uint32) {
	for i, p := range tf.players {
		if p.valid && p.team == team {
			controllers = append(controllers, makeEHandle(int32(i+1), int32(10+i)))
			pawns = append(pawns, makeEHandle(int32(101+i), int32(100+i)))
		}
	}
	return
}
