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

// Package domain defines the listeners, gates and modes of the client, shared by rules, decisions and events.
// Values follow §4.2, §2.4 and the enumerations of Appendix A.6 (REQ-CLI-012, REQ-CLI-030).
package domain

// Listener names a traffic listener (§4.2).
type Listener string

// Listeners of §4.2 that carry traffic.
const (
	DSPIngress  Listener = "dsp-ingress"
	MgmtIngress Listener = "mgmt-ingress"
	DSPEgress   Listener = "dsp-egress"
)

// Gate is a validation point.
type Gate string

// Gates of §2.4 and §4.9.
const (
	GateDSP       Gate = "dsp_message"
	GatePolicy    Gate = "policy_intake"
	GateCatalog   Gate = "catalog_entry"
	GateAdmission Gate = "agreement_admission"
)

// Mode is what a rule does with a classification.
type Mode string

// Modes of §2.4.
const (
	Observe Mode = "observe"
	Shadow  Mode = "shadow"
	Enforce Mode = "enforce"
)
