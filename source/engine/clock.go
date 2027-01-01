package main

import (
	st3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/sendtables"
	"math"
)

// IngameTick is the DEM packet index. The replicated game clock uses the
// server's NET_Tick instead. Convert once relative to the first output frame,
// retaining future deadlines and mid-round starts (including negative starts).
type sourceClock struct {
	origin float64
	synced bool
}

func (c sourceClock) relative(stamp float32) float32 {
	return float32(math.Round((float64(stamp)-c.origin)*64) / 64)
}

type ruleClock struct {
	start, warmEnd, restart                              float32
	hasStart, hasWarm, hasRestart                        bool
	waiting, technical, tTimeout, ctTimeout, bombDropped bool
	tLeft, ctLeft                                        float32
	phase                                                int32
}

func (c sourceClock) readRules(ent st3.Entity, tf *tickFrame) {
	if ent == nil {
		return
	}
	get := func(key string) st3.PropertyValue { v, _ := ent.PropertyValue("cs_gamerules_data." + key); return v }
	b := func(key string) bool { return get(key).IntVal != 0 }
	r := &tf.clock
	r.waiting = b("m_bMatchWaitingForResume")
	r.technical = b("m_bTechnicalTimeOut")
	r.tTimeout = b("m_bTerroristTimeOutActive")
	r.ctTimeout = b("m_bCTTimeOutActive")
	r.phase = int32(get("m_gamePhase").IntVal)
	if r.tTimeout {
		r.tLeft = get("m_flTerroristTimeOutRemaining").FloatVal
	}
	if r.ctTimeout {
		r.ctLeft = get("m_flCTTimeOutRemaining").FloatVal
	}
	if v, ok := ent.PropertyValue("cs_gamerules_data.m_bBombPlanted"); ok {
		tf.bombPlanted = v.IntVal != 0
	}
	r.bombDropped = !tf.bombPlanted && b("m_bBombDropped")
	if c.synced {
		if v := get("m_fRoundStartTime").FloatVal; v > 0 {
			r.start = c.relative(v)
			r.hasStart = true
		}
		if v := get("m_fWarmupPeriodEnd").FloatVal; tf.warmup && v > 0 {
			r.warmEnd = c.relative(v)
			r.hasWarm = true
		}
		if v := get("m_flRestartRoundTime").FloatVal; v > 0 {
			r.restart = c.relative(v)
			r.hasRestart = true
		}
	}
}

// Only estimate a deadline when there is no usable source timestamp.
// A warmup switch or a second freeze in the same event window is a new segment.
func fixClock(frames []tickFrame) {
	for i := 0; i < len(frames); {
		end := i + 1
		for end < len(frames) && frames[end].roundNum == frames[i].roundNum && frames[end].warmup == frames[i].warmup && !(frames[end].freeze && !frames[end-1].freeze) {
			end++
		}
		live := i
		for live < end && frames[live].freeze {
			live++
		}
		fallback := float32(live) / 64
		if live == end {
			fallback = float32(i)/64 + frames[i].freezeSeconds
		}
		for j := i; j < end; j++ {
			f := &frames[j]
			if !f.clock.hasStart {
				f.clock.start = fallback
			}
			for k := range f.events {
				if f.events[k].name == "round_start" {
					f.events[k].keys["timelimit"] = f.roundTime
				}
			}
		}
		i = end
	}
}

func ruleFields(ds *donorSchema, tf *tickFrame, base float32) []fieldUpdate {
	var out []fieldUpdate
	put := func(name string, val any) {
		if r, err := ds.resolve("CCSGameRulesProxy", "m_pGameRules."+name); err == nil {
			out = append(out, fieldUpdate{r.path, r.spec, val})
		}
	}
	c := tf.clock
	warm, restart := float32(0), float32(0)
	if c.hasWarm {
		warm = c.warmEnd + base
	}
	if c.hasRestart {
		restart = c.restart + base
	}
	put("m_iRoundTime", tf.roundTime)
	put("m_fRoundStartTime", base+c.start)
	put("m_iFreezeTime", int32(tf.freezeSeconds))
	put("m_bFreezePeriod", tf.freeze)
	put("m_totalRoundsPlayed", tf.totalRoundsPlayed)
	put("m_bWarmupPeriod", tf.warmup)
	put("m_fWarmupPeriodEnd", warm)
	put("m_flRestartRoundTime", restart)
	put("m_bHasMatchStarted", !tf.warmup)
	put("m_bBombPlanted", tf.bombPlanted)
	put("m_bBombDropped", c.bombDropped)
	put("m_bTechnicalTimeOut", c.technical)
	put("m_bMatchWaitingForResume", c.waiting)
	put("m_bTerroristTimeOutActive", c.tTimeout)
	put("m_bCTTimeOutActive", c.ctTimeout)
	put("m_flTerroristTimeOutRemaining", c.tLeft)
	put("m_flCTTimeOutRemaining", c.ctLeft)
	put("m_gamePhase", c.phase)
	addRoundPresentation(put, tf)
	// Pauses already accounted for by the source clock must not be
	// subtracted a second time by a donor's game rules baseline.
	put("m_bGamePaused", false)
	put("m_nTotalPausedTicks", int32(0))
	put("m_nPauseStartTick", int32(0))
	return out
}

// Some Source 2 consumers trigger events even for a repeated identical field
// value. In particular re-sending m_eRoundWinReason on a clock change can
// announce the same round twice. Keep all rule deltas edge-triggered.
func changedRuleFields(ds *donorSchema, now, previous *tickFrame, base float32) []fieldUpdate {
	current, prior := ruleFields(ds, now, base), ruleFields(ds, previous, base)
	out := current[:0]
	for i, field := range current {
		if i >= len(prior) || comparePaths(field.path, prior[i].path) != 0 || field.val != prior[i].val {
			out = append(out, field)
		}
	}
	return out
}

type plantedState struct {
	position                              [3]float64
	blow, length, defuseEnd, defuseLength float32
	site                                  int32
	defuser                               uint32
	ticking, defused                      bool
}

func (c sourceClock) captureBomb(ent st3.Entity, defuser uint32) *plantedState {
	if ent == nil || !c.synced {
		return nil
	}
	get := func(key string) st3.PropertyValue { v, _ := ent.PropertyValue(key); return v }
	if get("m_flC4Blow").FloatVal <= 0 {
		return nil
	}
	pos := ent.Position()
	b := &plantedState{
		position: [3]float64{pos.X, pos.Y, pos.Z},
		site:     int32(get("m_nBombSite").IntVal), length: get("m_flTimerLength").FloatVal,
		blow: c.relative(get("m_flC4Blow").FloatVal), ticking: get("m_bBombTicking").IntVal != 0,
		defused: get("m_bBombDefused").IntVal != 0, defuser: defuser,
	}
	if defuser != cs2InvalidHandle {
		b.defuseEnd = c.relative(get("m_flDefuseCountDown").FloatVal)
		b.defuseLength = get("m_flDefuseLength").FloatVal
	}
	return b
}
func syncPlant(ds *donorSchema, ops *[]entityOp, now, prev *plantedState, base float32, round int) {
	cid, ok := ds.baselineClasses["CPlantedC4"]
	if !ok || now == nil && prev == nil {
		return
	}
	op := entityOp{index: 201, classID: cid, serial: int32(200 + round)}
	if now == nil {
		op.cmd = 3
		*ops = append(*ops, op)
		return
	}
	if prev != nil && *prev == *now {
		return
	}
	if prev == nil {
		op.cmd = 2
	}
	put := func(name string, val any) {
		if r, err := ds.resolve("CPlantedC4", name); err == nil {
			op.updates = append(op.updates, fieldUpdate{r.path, r.spec, val})
		}
	}
	if prev == nil {
		put("CBodyComponent.m_hModel", resourceID("weapons/models/c4/weapon_c4.vmdl"))
		put("CBodyComponent.m_flScale", float32(1))
		put("CBodyComponent.m_MeshGroupMask", ^uint64(0))
		put("m_iItemDefinitionIndex", uint32(49))
		put("m_bInitialized", true)
		put("m_hOwner", cs2InvalidHandle)
		put("m_iTeamNum", uint32(0))
	}
	if prev == nil || now.position != prev.position {
		for i, k := range []string{"X", "Y", "Z"} {
			cell, v := worldToCellVec(now.position[i])
			put("CBodyComponent.m_cell"+k, cell)
			put("CBodyComponent.m_vec"+k, v)
		}
	}
	put("m_bBombTicking", now.ticking)
	put("m_bBombDefused", now.defused)
	put("m_nBombSite", now.site)
	put("m_flTimerLength", now.length)
	put("m_flC4Blow", base+now.blow)
	put("m_hBombDefuser", now.defuser)
	put("m_bBeingDefused", now.defuser != cs2InvalidHandle)
	put("m_flDefuseLength", now.defuseLength)
	end := float32(0)
	if now.defuser != cs2InvalidHandle {
		end = base + now.defuseEnd
	}
	put("m_flDefuseCountDown", end)
	*ops = append(*ops, op)
}
