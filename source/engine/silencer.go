package main

import st3 "github.com/markus-wa/demoinfocs-golang/v3/pkg/demoinfocs/sendtables"

// M4A1-S and USP-S share network classes with their unsuppressed siblings.
// Every instance must override the donor's silencer flag and weapon mode,
// including when the instance is created directly on a seek keyframe.
// MP5-SD has an integral suppressor in its own model, not a removable one.
type weaponSilencerState struct {
	on   bool
	mode uint32
}

func tracksSilencer(def int) bool {
	switch def {
	case 16, 60, 32, 61, 23, 33:
		return true
	}
	return false
}

func silencerFromSource(def int, on, hasOn bool, mode uint32, hasMode bool) weaponSilencerState {
	switch def {
	case 60, 61:
		// The recorded flag wins, even if the gun is currently switching
		// modes. If that field is missing, use the recorded mode; if both
		// fields are missing, use the weapon's normal attached state.
		if !hasOn {
			on = !hasMode || mode == 1
		}
		if !hasMode || mode > 1 {
			mode = 0
			if on {
				mode = 1
			}
		}
		return weaponSilencerState{on: on, mode: mode}
	case 23:
		// Preserve native network values if available, but never infer a
		// detachable suppressor or swap MP5-SD to the MP7 model.
		if !hasMode || mode > 1 {
			mode = 0
		}
		return weaponSilencerState{on: hasOn && on, mode: mode}
	default:
		// Non-suppressed shared-class variants must not inherit an
		// attached silencer or alternate mode from an S-variant baseline.
		return weaponSilencerState{}
	}
}

func readWeaponSilencer(entity st3.Entity, def int) weaponSilencerState {
	if !tracksSilencer(def) {
		return weaponSilencerState{}
	}
	if entity == nil {
		return silencerFromSource(def, false, false, 0, false)
	}
	on, hasOn := entity.PropertyValue("m_bSilencerOn")
	mode, hasMode := entity.PropertyValue("m_weaponMode")
	return silencerFromSource(def, on.IntVal != 0, hasOn, uint32(mode.IntVal), hasMode)
}

// Independently emit state on creation and on a change, not just on firing
// or a skin update. The normal seek entity journal retains both fields.
func appendWeaponSilencer(updates []fieldUpdate, ds *donorSchema, class string, def int, state, prior weaponSilencerState, created bool) []fieldUpdate {
	if !tracksSilencer(def) || (!created && state == prior) {
		return updates
	}
	if rf, err := ds.resolve(class, "m_bSilencerOn"); err == nil {
		updates = append(updates, fieldUpdate{path: rf.path, spec: rf.spec, val: state.on})
	}
	if rf, err := ds.resolve(class, "m_weaponMode"); err == nil {
		updates = append(updates, fieldUpdate{path: rf.path, spec: rf.spec, val: state.mode})
	}
	return updates
}
