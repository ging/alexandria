/*
 * Copyright (C) 2026 - Universidad Politécnica de Madrid - UPM
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

// Package domain implements the client state machine as a pure function of the last accepted snapshot and the local instant.
// A failed sync never changes the state; E2 is t_l ≥ validUntil and E3 is t_l − validUntil ≥ max_staleness (§4.5, REQ-SYS-008, REQ-CLI-002, REQ-CLI-008, REQ-CLI-018).
package domain

import "github.com/ging/alexandria/internal/core/timex"

// State is a client state of §4.5.
type State string

// States of §4.5.
const (
	Onboarding State = "Onboarding"
	Active     State = "Active"
	Transition State = "Transition"
	Degraded   State = "Degraded"
	FailClosed State = "FailClosed"
)

// StateAt computes the state at tL.
func StateAt(s *Snapshot, tL timex.Instant) State {
	switch {
	case s == nil:
		return Onboarding
	case tL < s.ValidUntil:
		if len(s.InForce(tL)) <= 1 {
			return Active
		}
		return Transition
	case tL.Sub(s.ValidUntil) < s.Params.Freshness.MaxStaleness:
		return Degraded
	}
	return FailClosed
}
