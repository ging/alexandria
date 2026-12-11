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

// Package lifecycle defines the version record with its class and its four dates, as carried by listings and version records.
// Shared by hub and client so both read the same dates (§3.8, REQ-SYS-004).
package lifecycle

import (
	"sort"

	"github.com/ging/alexandria/internal/core/ni"
	"github.com/ging/alexandria/internal/core/semver"
	"github.com/ging/alexandria/internal/core/timex"
)

// Class is the change class computed by N4.
type Class string

// Change classes of §3.3.2.
const (
	Initial    Class = "initial"
	Compatible Class = "compatible"
	Breaking   Class = "breaking"
)

// Record is the record object of §3.8; RevokedFrom is nil while the version is not revoked.
type Record struct {
	ID             string         `json:"id"`
	Namespace      string         `json:"namespace"`
	Version        semver.Version `json:"version"`
	Manifest       ni.Digest      `json:"manifest"`
	Class          Class          `json:"class"`
	PublishedAt    timex.Instant  `json:"published_at"`
	NewContentFrom timex.Instant  `json:"new_content_from"`
	EnforcedFrom   timex.Instant  `json:"enforced_from"`
	RevokedFrom    *timex.Instant `json:"revoked_from"`
}

// Revoked reports whether the record carries revoked_from.
func (r Record) Revoked() bool { return r.RevokedFrom != nil }

// SameDates reports whether two records carry identical published, new-content and enforced dates.
func (r Record) SameDates(o Record) bool {
	return r.PublishedAt == o.PublishedAt && r.NewContentFrom == o.NewContentFrom && r.EnforcedFrom == o.EnforcedFrom
}

// SortAsc orders records by version, lowest first.
func SortAsc(rs []Record) []Record {
	out := append([]Record(nil), rs...)
	sort.Slice(out, func(i, j int) bool { return semver.Less(out[i].Version, out[j].Version) })
	return out
}

// Find returns the record of v.
func Find(rs []Record, v semver.Version) (Record, bool) {
	for _, r := range rs {
		if semver.Compare(r.Version, v) == 0 {
			return r, true
		}
	}
	return Record{}, false
}

// Greatest returns the greatest version in rs, optionally skipping revoked ones.
func Greatest(rs []Record, skipRevoked bool) (Record, bool) {
	var best Record
	found := false
	for _, r := range rs {
		if skipRevoked && r.Revoked() {
			continue
		}
		if !found || semver.Less(best.Version, r.Version) {
			best, found = r, true
		}
	}
	return best, found
}
