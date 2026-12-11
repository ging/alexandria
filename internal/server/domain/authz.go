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

// Package domain implements the §3.5 authorization table as a pure function of operation, principal and steward membership.
// The steward list is read on every request by the caller, so a removal takes effect at once (REQ-HUB-017, REQ-HUB-023).
package domain

// Op is one row of the §3.5 authorization table.
type Op int

// Rows of the §3.5 table.
const (
	OpPublic       Op = iota // public reads
	OpAdmin                  // create namespaces, assign and remove stewards, global events
	OpListStewards           // list the stewards of ns
	OpNamespace              // vocabularies, drafts, candidates, revocations and events of ns
)

// Decision is the outcome of Decide.
type Decision int

// Outcomes of Decide.
const (
	Allow Decision = iota
	Unauthenticated
	Forbidden
)

// Decide applies the §3.5 table; p is nil when the request carries no token.
func Decide(op Op, p *Principal, isSteward bool) Decision {
	if op == OpPublic {
		return Allow
	}
	if p == nil {
		return Unauthenticated
	}
	switch op {
	case OpAdmin:
		if p.IsAdmin {
			return Allow
		}
	case OpListStewards:
		if p.IsAdmin || isSteward {
			return Allow
		}
	case OpNamespace:
		if isSteward {
			return Allow
		}
	}
	return Forbidden
}
