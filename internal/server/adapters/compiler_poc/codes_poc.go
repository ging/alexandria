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

// Package compiler_poc declares the PoC-only finding codes of compiler_poc, outside the closed F5 catalog and marked as such (DP-6).
// They stand in for the N1–N5 codes of the profile-language spec, which is not available (REQ-HUB-001).
package compiler_poc

import "github.com/ging/alexandria/internal/core/codes"

// PoC substitutes for the N1–N5 codes of the language spec (not in F5).
const (
	PocN1 codes.Code = "POC_N1"
	PocN2 codes.Code = "POC_N2"
	PocN3 codes.Code = "POC_N3"
	PocN4 codes.Code = "POC_N4"
	PocN5 codes.Code = "POC_N5"
)
