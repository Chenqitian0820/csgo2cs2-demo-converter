package main

import (
	"fmt"
	"strings"
)

// The frontend already saves the engine stream in its per-output log.
// Only log changes. Omit account IDs, avatars, custom names and inventory IDs.
type hudTrace struct {
	lines                                     [10]string
	lastRound                                 int
	lastClock                                 float32
	lastFreeze, lastWarm, lastPlant, lastDrop bool
	looks, synthetic, plants                  int
}

func (d *hudTrace) rules(tf *tickFrame, i int) {
	if i == 0 || tf.roundNum != d.lastRound || tf.clock.start != d.lastClock || tf.freeze != d.lastFreeze || tf.warmup != d.lastWarm || tf.bombPlanted != d.lastPlant || tf.clock.bombDropped != d.lastDrop {
		if tf.bombPlanted && !d.lastPlant {
			d.plants++
		}
		fmt.Printf("[HUD] t=%.3f round_event=%d played=%d freeze=%t warm=%t start=%.3f limit=%d planted=%t dropped=%t netclock=%t\n", float64(i)/64, tf.roundNum, tf.totalRoundsPlayed, tf.freeze, tf.warmup, tf.clock.start, tf.roundTime, tf.bombPlanted, tf.clock.bombDropped, tf.clock.hasStart)
		d.lastRound, d.lastClock, d.lastFreeze, d.lastWarm, d.lastPlant, d.lastDrop = tf.roundNum, tf.clock.start, tf.freeze, tf.warmup, tf.bombPlanted, tf.clock.bombDropped
	}
}
func (d *hudTrace) player(slot, i int, ps *playerSnap, changed bool, anim uint32, app weaponAppearance) {
	if anim == animInspect {
		if ps.hasLook {
			d.looks++
		} else {
			d.synthetic++
		}
	}
	if !changed && anim == 0 {
		return
	}
	var str strings.Builder
	fmt.Fprintf(&str, "team=%d alive=%t held=%d paint=%d mesh=%d ammo=%v inventory=", ps.team, ps.alive, ps.weaponDef, ps.weaponItem.recordedPaintKit(), recordedWeaponMesh(ps.weaponDef, ps.weaponItem, app), ps.ammo())
	for _, w := range ps.inventory {
		fmt.Fprintf(&str, "%d,", w.weaponDef)
	}
	line := str.String()
	if line != d.lines[slot] || anim != 0 {
		d.lines[slot] = line
		fmt.Printf("[HUD] t=%.3f slot=%d %s anim=%d\n", float64(i)/64, slot, line, anim)
	}
}
