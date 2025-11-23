package realtime

import (
	"encoding/json"
	"sync"
)

// RealtimePresence handles presence state synchronization
type RealtimePresence struct {
	channel      *Channel
	state        PresenceState
	pendingDiffs []RawPresenceDiff
	joinRef      string
	caller       presenceCaller
	mu           sync.RWMutex
}

type presenceCaller struct {
	onJoin  PresenceOnJoinCallback
	onLeave PresenceOnLeaveCallback
	onSync  PresenceOnSyncCallback
}

// PresenceOptions holds presence options
type PresenceOptions struct {
	Events struct {
		State string
		Diff  string
	}
}

// NewPresence creates a new presence handler
func NewPresence(channel *Channel, opts *PresenceOptions) *RealtimePresence {
	p := &RealtimePresence{
		channel:      channel,
		state:        make(PresenceState),
		pendingDiffs: make([]RawPresenceDiff, 0),
		caller: presenceCaller{
			onJoin:  func(key string, currentPresences, newPresences []Presence) {},
			onLeave: func(key string, currentPresences, leftPresences []Presence) {},
			onSync:  func() {},
		},
	}

	stateEvent := "presence_state"
	diffEvent := "presence_diff"
	if opts != nil && opts.Events.State != "" {
		stateEvent = opts.Events.State
	}
	if opts != nil && opts.Events.Diff != "" {
		diffEvent = opts.Events.Diff
	}

	// Handle presence_state events
	channel.on(stateEvent, map[string]string{}, func(payload interface{}) {
		p.handleState(payload)
	})

	// Handle presence_diff events
	channel.on(diffEvent, map[string]string{}, func(payload interface{}) {
		p.handleDiff(payload)
	})

	// Trigger presence events through channel
	p.onJoin(func(key string, currentPresences, newPresences []Presence) {
		channel.trigger("presence", PresenceJoinPayload{
			Event:            PresenceJoin,
			Key:              key,
			CurrentPresences: currentPresences,
			NewPresences:     newPresences,
		})
	})

	p.onLeave(func(key string, currentPresences, leftPresences []Presence) {
		channel.trigger("presence", PresenceLeavePayload{
			Event:            PresenceLeave,
			Key:              key,
			CurrentPresences: currentPresences,
			LeftPresences:    leftPresences,
		})
	})

	p.onSync(func() {
		channel.trigger("presence", map[string]string{"event": "sync"})
	})

	return p
}

// handleState handles presence_state events
func (p *RealtimePresence) handleState(payload interface{}) {
	p.mu.Lock()
	defer p.mu.Unlock()

	var rawState RawPresenceState
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &rawState); err != nil {
		return
	}

	p.joinRef = p.channel.joinRef
	p.state = syncState(p.state, rawState, p.caller.onJoin, p.caller.onLeave)

	// Process pending diffs
	for _, diff := range p.pendingDiffs {
		p.state = syncDiff(p.state, diff, p.caller.onJoin, p.caller.onLeave)
	}
	p.pendingDiffs = make([]RawPresenceDiff, 0)

	p.caller.onSync()
}

// handleDiff handles presence_diff events
func (p *RealtimePresence) handleDiff(payload interface{}) {
	p.mu.Lock()
	defer p.mu.Unlock()

	var rawDiff RawPresenceDiff
	data, _ := json.Marshal(payload)
	if err := json.Unmarshal(data, &rawDiff); err != nil {
		return
	}

	if p.inPendingSyncState() {
		p.pendingDiffs = append(p.pendingDiffs, rawDiff)
	} else {
		p.state = syncDiff(p.state, rawDiff, p.caller.onJoin, p.caller.onLeave)
		p.caller.onSync()
	}
}

// syncState synchronizes presence state
func syncState(
	currentState PresenceState,
	newState RawPresenceState,
	onJoin PresenceOnJoinCallback,
	onLeave PresenceOnLeaveCallback,
) PresenceState {
	state := clonePresenceState(currentState)
	transformedState := transformState(newState)
	joins := make(PresenceState)
	leaves := make(PresenceState)

	// Find leaves
	for key, presences := range state {
		if _, exists := transformedState[key]; !exists {
			leaves[key] = presences
		}
	}

	// Find joins
	for key, newPresences := range transformedState {
		currentPresences, exists := state[key]
		if exists {
			newRefs := make(map[string]bool)
			for _, p := range newPresences {
				newRefs[p.PresenceRef] = true
			}
			curRefs := make(map[string]bool)
			for _, p := range currentPresences {
				curRefs[p.PresenceRef] = true
			}

			// Find joined presences
			joinedPresences := make([]Presence, 0)
			for _, p := range newPresences {
				if !curRefs[p.PresenceRef] {
					joinedPresences = append(joinedPresences, p)
				}
			}

			// Find left presences
			leftPresences := make([]Presence, 0)
			for _, p := range currentPresences {
				if !newRefs[p.PresenceRef] {
					leftPresences = append(leftPresences, p)
				}
			}

			if len(joinedPresences) > 0 {
				joins[key] = joinedPresences
			}
			if len(leftPresences) > 0 {
				leaves[key] = leftPresences
			}
		} else {
			joins[key] = newPresences
		}
	}

	return syncDiff(state, RawPresenceDiff{
		Joins:  convertToRawState(joins),
		Leaves: convertToRawState(leaves),
	}, onJoin, onLeave)
}

// syncDiff applies presence diff
func syncDiff(
	state PresenceState,
	diff RawPresenceDiff,
	onJoin PresenceOnJoinCallback,
	onLeave PresenceOnLeaveCallback,
) PresenceState {
	joins := transformState(diff.Joins)
	leaves := transformState(diff.Leaves)

	// Handle joins
	for key, newPresences := range joins {
		currentPresences := state[key]
		if currentPresences == nil {
			currentPresences = make([]Presence, 0)
		}

		state[key] = clonePresences(newPresences)

		if len(currentPresences) > 0 {
			joinedRefs := make(map[string]bool)
			for _, p := range state[key] {
				joinedRefs[p.PresenceRef] = true
			}

			curPresences := make([]Presence, 0)
			for _, p := range currentPresences {
				if !joinedRefs[p.PresenceRef] {
					curPresences = append(curPresences, p)
				}
			}

			state[key] = append(curPresences, state[key]...)
		}

		if onJoin != nil {
			onJoin(key, currentPresences, newPresences)
		}
	}

	// Handle leaves
	for key, leftPresences := range leaves {
		currentPresences := state[key]
		if currentPresences == nil {
			continue
		}

		refsToRemove := make(map[string]bool)
		for _, p := range leftPresences {
			refsToRemove[p.PresenceRef] = true
		}

		remaining := make([]Presence, 0)
		for _, p := range currentPresences {
			if !refsToRemove[p.PresenceRef] {
				remaining = append(remaining, p)
			}
		}

		state[key] = remaining

		if onLeave != nil {
			onLeave(key, remaining, leftPresences)
		}

		if len(remaining) == 0 {
			delete(state, key)
		}
	}

	return state
}

// transformState transforms raw presence state
func transformState(rawState RawPresenceState) PresenceState {
	state := make(PresenceState)

	for key, metas := range rawState {
		presences := make([]Presence, 0, len(metas.Metas))
		for _, meta := range metas.Metas {
			p := Presence{
				PresenceRef: meta.PhxRef,
				Data:        meta.Data,
			}
			presences = append(presences, p)
		}
		state[key] = presences
	}

	return state
}

// convertToRawState converts presence state to raw format
func convertToRawState(state PresenceState) RawPresenceState {
	rawState := make(RawPresenceState)

	for key, presences := range state {
		metas := make([]RawPresenceMeta, 0, len(presences))
		for _, p := range presences {
			metas = append(metas, RawPresenceMeta{
				PhxRef: p.PresenceRef,
				Data:   p.Data,
			})
		}
		rawState[key] = RawPresenceMetas{Metas: metas}
	}

	return rawState
}

// clonePresenceState creates a deep copy of presence state
func clonePresenceState(state PresenceState) PresenceState {
	newState := make(PresenceState)
	for key, presences := range state {
		newState[key] = clonePresences(presences)
	}
	return newState
}

// clonePresences creates a deep copy of presence slice
func clonePresences(presences []Presence) []Presence {
	clone := make([]Presence, len(presences))
	for i, p := range presences {
		clone[i] = Presence{
			PresenceRef: p.PresenceRef,
			Data:        cloneMap(p.Data),
		}
	}
	return clone
}

// cloneMap creates a deep copy of a map
func cloneMap(m map[string]interface{}) map[string]interface{} {
	if m == nil {
		return nil
	}
	clone := make(map[string]interface{})
	for k, v := range m {
		clone[k] = v
	}
	return clone
}

// onJoin sets the join callback
func (p *RealtimePresence) onJoin(callback PresenceOnJoinCallback) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.caller.onJoin = callback
}

// onLeave sets the leave callback
func (p *RealtimePresence) onLeave(callback PresenceOnLeaveCallback) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.caller.onLeave = callback
}

// onSync sets the sync callback
func (p *RealtimePresence) onSync(callback PresenceOnSyncCallback) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.caller.onSync = callback
}

// inPendingSyncState checks if presence is in pending sync state
func (p *RealtimePresence) inPendingSyncState() bool {
	return p.joinRef == "" || p.joinRef != p.channel.joinRef
}
