package main

import (
	"math"
	"strings"

	st3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/sendtables"
)

// A skin's attributes and fallback fields can arrive in separate packets.
// Cache immutable snapshots, invalidate on the corresponding sendprops, and
// remove the binding on entity destruction. Never mutate a prior frame's slice.
type itemBinding struct {
	dirty bool
	snap  weaponItem
}
type itemCache map[st3.Entity]*itemBinding

func readWeaponItem(entity st3.Entity, cache itemCache) weaponItem {
	if cache == nil {
		return snapshotItem(entity)
	}
	binding := cache[entity]
	if binding == nil {
		binding = &itemBinding{dirty: true}
		invalidate := func(st3.PropertyValue) { binding.dirty = true }
		for _, p := range entity.Properties() {
			name := p.Name()
			if strings.HasPrefix(name, "m_AttributeManager.m_Item.") || strings.HasPrefix(name, "m_OriginalOwnerXuid") || strings.HasPrefix(name, "m_nFallback") || name == "m_flFallbackWear" {
				p.OnUpdate(invalidate)
			}
		}
		cache[entity] = binding
		entity.OnDestroy(func() { delete(cache, entity) })
	}
	if binding.dirty {
		binding.snap = snapshotItem(entity)
		binding.dirty = false
	}
	return binding.snap
}

func validPaint(raw uint32) int32 {
	v := math.Float32frombits(raw)
	if v > 0 && v < 1<<24 && v == float32(int32(v)) {
		return int32(v)
	}
	if raw > 0 && raw < 1<<16 {
		return int32(raw)
	} // old integer encoding
	return 0
}

// Preserve networked values (including fractional seeds and sticker bits).
// Only fill the individual missing members of the paint/seed/wear triplet.
func (item weaponItem) normalized() weaponItem {
	kit := item.recordedPaintKit()
	if kit <= 0 {
		return item
	}
	var found [3]bool
	var attrs []weaponAttribute
	for _, a := range item.attributes {
		if a.definition >= 6 && a.definition <= 8 {
			i := a.definition - 6
			if found[i] || (i == 0 && validPaint(a.raw) == 0) {
				continue
			}
			if i == 0 && math.Float32frombits(a.raw) != float32(validPaint(a.raw)) {
				a.raw = math.Float32bits(float32(validPaint(a.raw)))
				a.initial = a.raw
			}
			found[i] = true
		}
		attrs = append(attrs, a)
	}
	wear := item.wear
	if !(wear >= 0 && wear <= 1) {
		wear = 0
	}
	for i, x := range []float32{float32(kit), float32(item.seed), wear} {
		if !found[i] && (i == 0 || item.paintKit == kit) && len(attrs) < 32 {
			bits := math.Float32bits(x)
			attrs = append(attrs, weaponAttribute{definition: uint32(6 + i), raw: bits, initial: bits})
		}
	}
	item.attributes = attrs
	return item
}
