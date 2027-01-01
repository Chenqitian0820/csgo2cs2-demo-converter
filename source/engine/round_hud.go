package main

import (
	"fmt"
	"math"
)

// Source 2 publishes round banners through game-rule data and rolling 8-bit
// change counters. Updating just the legacy round_end event does not update HUD.
type roundPresentation struct {
	startCount, endCount                              uint8
	startNumber, winner, reason, winStatus, winReason int32
	timer, playerCount, legacy                        int32
	noMusic                                           bool
	message, fact                                     string
	factSlot, factValue                               int32
}

func nativeRoundCounters(ds *donorSchema) bool {
	_, a := ds.resolve("CCSGameRulesProxy", "m_pGameRules.m_nRoundStartCount")
	_, b := ds.resolve("CCSGameRulesProxy", "m_pGameRules.m_nRoundEndCount")
	return a == nil && b == nil
}

func roundKey(ev capturedEvent, k string) int32 { return int32(toInt64(ev.keys[k])) }
func eventSlot(ev capturedEvent, k string) int {
	if _, ok := ev.keys[k]; !ok {
		return -1
	}
	return int(roundKey(ev, k))
}
func validSlot(s int) bool { return s >= 0 && s < 10 }

// Work over already resampled source frames so same-tick MVP-before-round_end
// events and late MVP statistics are handled without duplicate announcements.
func fixRoundPresentation(frames []tickFrame, metas []playerMeta, estimate bool) {
	var state roundPresentation
	state.factSlot = -1
	for begin := 0; begin < len(frames); {
		end := begin + 1
		for end < len(frames) && frames[end].roundNum == frames[begin].roundNum {
			end++
		}
		initial := frames[begin].players
		var kills [10]int
		winner, reason := int32(0), int32(0)
		endAt := -1
		mvpAt := -1
		var actualMVP capturedEvent
		// Identify the genuine end and MVP; exclude warmup and game-start announcements.
		for j := begin; j < end; j++ {
			f := &frames[j]
			for _, ev := range f.events {
				switch ev.name {
				case "round_end":
					w, r := roundKey(ev, "winner"), roundKey(ev, "reason")
					if !f.warmup && ((w == 2 || w == 3) || r == 10) && r != 16 && endAt < 0 {
						endAt = j
						winner = w
						reason = r
					}
				case "round_mvp":
					if !f.warmup && mvpAt < 0 && validSlot(eventSlot(ev, "userid")) {
						mvpAt = j
						actualMVP = ev
					}
				}
			}
		}
		if endAt >= 0 {
			for j := begin; j <= endAt; j++ {
				for _, ev := range frames[j].events {
					if ev.name != "player_death" {
						continue
					}
					a, v := eventSlot(ev, "attacker"), eventSlot(ev, "userid")
					if validSlot(a) && validSlot(v) && a != v && frames[j].players[a].team != frames[j].players[v].team {
						kills[a]++
					}
				}
			}
		}
		chosen := actualMVP
		mode := "recorded"
		// Native score updates can be delayed after round_end. Use a unique MVP
		// counter increase before considering an estimate based on round objectives.
		if endAt >= 0 && mvpAt < 0 && (winner == 2 || winner == 3) {
			candidate := -1
			for i, pl := range frames[end-1].players {
				if pl.valid && pl.team == int(winner) && pl.mvps > initial[i].mvps {
					if candidate != -1 {
						candidate = -2
						break
					}
					candidate = i
				}
			}
			if candidate >= 0 {
				mode = "scoreboard"
			}
			inferredReason := int32(1)
			// The source records which player planted or defused. When the
			// result is explicitly the bomb outcome, this is a stronger
			// fallback than picking an arbitrary top fragger.
			if candidate < 0 && estimate && (reason == 1 || reason == 7) {
				objective := "bomb_planted"
				inferredReason = 2
				if reason == 7 {
					objective = "bomb_defused"
					inferredReason = 3
				}
				objectiveSlot := -1
				for j := begin; j <= endAt; j++ {
					for _, event := range frames[j].events {
						if event.name == objective {
							slot := eventSlot(event, "userid")
							if validSlot(slot) && frames[j].players[slot].team == int(winner) {
								objectiveSlot = slot
							}
						}
					}
				}
				if objectiveSlot >= 0 {
					candidate = objectiveSlot
					mode = "estimated-objective"
				}
			}
			if candidate < 0 && estimate {
				candidate = -1
				best := 0
				for i, k := range kills {
					if !frames[endAt].players[i].valid || frames[endAt].players[i].team != int(winner) || k <= 0 {
						continue
					}
					if k > best {
						candidate = i
						best = k
					} else if k == best {
						candidate = -2
					}
				}
				mode = "estimated-kills"
				inferredReason = 1
			}

			if candidate >= 0 {
				chosen = capturedEvent{name: "round_mvp", keys: map[string]any{"userid": int32(candidate), "reason": inferredReason, "nomusic": int32(1)}}
				// Inferred scoreboard awards preserve the known player, but the reason is
				// only shown if we know it. Plant/defuse reason is determined from events.
				if mode == "scoreboard" {
					for j := begin; j <= endAt; j++ {
						for _, ev := range frames[j].events {
							if eventSlot(ev, "userid") != candidate {
								continue
							}
							if reason == 1 && ev.name == "bomb_planted" {
								chosen.keys["reason"] = int32(2)
							}
							if reason == 7 && ev.name == "bomb_defused" {
								chosen.keys["reason"] = int32(3)
							}
						}
					}
				}
				mvpAt = endAt
			}
		}
		// Retain result after the next start, as native demos do, but clear the
		// live win status as soon as the new round begins.
		for j := begin; j < end; j++ {
			f := &frames[j]
			var out []capturedEvent
			for _, ev := range f.events {
				switch ev.name {
				case "round_start":
					state.startCount++
					state.startNumber = f.totalRoundsPlayed + 1
					state.winReason = 0
					state.winStatus = 0
				case "round_mvp":
					// Reinsert one award only, after the result on the same/next tick.
					if endAt >= 0 {
						continue
					}
				case "round_end":
					if j == endAt {
						state.endCount++
						state.winner = winner
						state.reason = reason
						state.winReason = reason
						state.winStatus = winner
						state.message, _ = ev.keys["message"].(string)
						state.legacy = roundKey(ev, "legacy")
						state.playerCount = roundKey(ev, "player_count")
						if state.playerCount <= 0 {
							for _, p := range f.players {
								if p.valid && (p.team == 2 || p.team == 3) {
									state.playerCount++
								}
							}
						}
						state.noMusic = true
						state.timer = int32(math.Max(0, math.Min(float64(f.roundTime), float64(f.roundTime)+float64(f.clock.start)-float64(j)/64)))
						state.fact = ""
						state.factSlot = -1
						state.factValue = 0
						if mvpAt >= 0 && roundKey(chosen, "reason") == 1 {
							slot := eventSlot(chosen, "userid")
							if validSlot(slot) && kills[slot] > 0 {
								state.fact = "#funfact_killed_enemies:f"
								state.factSlot = int32(slot)
								state.factValue = int32(kills[slot])
							}
						}
					}
				}
				out = append(out, ev)
			}
			if endAt >= 0 && mvpAt >= 0 && j == max(endAt, mvpAt) {
				slot := eventSlot(chosen, "userid")
				if validSlot(slot) {
					if _, known := chosen.keys["value"]; !known && roundKey(chosen, "reason") == 1 {
						chosen.keys["value"] = int32(kills[slot])
					}
					out = append(out, chosen)
					name := ""
					if slot < len(metas) {
						name = metas[slot].name
					}
					fmt.Printf("[MVP] round_event=%d source=%s slot=%d player=%q reason=%d kills=%d\n", f.roundNum, mode, slot, name, roundKey(chosen, "reason"), kills[slot])
				}
			} else if endAt == j && mvpAt < 0 {
				fmt.Printf("[MVP] round_event=%d source=unavailable (no unique recorded or estimated MVP)\n", f.roundNum)
			}
			// No banner state from the unrelated donor may survive initialization.
			f.roundHUD = state
			if len(out) > 0 || len(f.events) > 0 {
				f.events = out
			}
		}
		begin = end
	}
}

func addRoundPresentation(put func(string, any), tf *tickFrame) {
	h := tf.roundHUD
	put("m_nRoundStartCount", h.startCount)
	put("m_iRoundStartRoundNumber", h.startNumber)
	put("m_nRoundEndCount", h.endCount)
	put("m_iRoundWinStatus", h.winStatus)
	put("m_eRoundWinReason", h.winReason)
	put("m_bRoundInProgress", !tf.warmup && !tf.freeze && h.winStatus == 0)
	put("m_iRoundEndWinnerTeam", h.winner)
	put("m_eRoundEndReason", h.reason)
	put("m_sRoundEndMessage", h.message)
	put("m_iRoundEndPlayerCount", h.playerCount)
	put("m_iRoundEndLegacy", h.legacy)
	put("m_bRoundEndNoMusic", h.noMusic)
	put("m_bRoundEndShowTimerDefend", false)
	put("m_iRoundEndTimerTime", h.timer)
	put("m_sRoundEndFunFactToken", h.fact)
	put("m_iRoundEndFunFactPlayerSlot", h.factSlot)
	put("m_iRoundEndFunFactData1", h.factValue)
	put("m_iRoundEndFunFactData2", int32(0))
	put("m_iRoundEndFunFactData3", int32(0))
}
