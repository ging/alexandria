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

// Package domain decides which packages the periodic collection keeps: listed versions and versions of registered agreements.
// Everything else may be deleted and re-downloaded if it reappears (§4.10, REQ-SYS-006, REQ-CLI-017, REQ-CLI-033).
package domain

import (
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/ni"
)

// Keep returns the manifests to keep: those in versions[] of the last listing and those referenced by agreements.
func Keep(listed []lifecycle.Record, agreements []ni.Digest) map[ni.Digest]bool {
	out := map[ni.Digest]bool{}
	for _, r := range listed {
		out[r.Manifest] = true
	}
	for _, d := range agreements {
		out[d] = true
	}
	return out
}
