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

// Package lifecycle defines the listing and version-record documents, the membership rule and the sync.sequence and dates continuity checks.
// The hub builds listings with Build and the client checks them with CheckContinuity (REQ-HUB-008, REQ-HUB-009, REQ-CLI-004).
package lifecycle

import (
	"bytes"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/ni"
	"github.com/ging/alexandria/internal/core/semver"
	"github.com/ging/alexandria/internal/core/timex"
)

// ListingSubject is the credentialSubject of the versions listing (§3.8).
type ListingSubject struct {
	ID        string   `json:"id"`
	Namespace string   `json:"namespace"`
	Sequence  uint64   `json:"sequence"`
	Versions  []Record `json:"versions"`
}

// Members applies the membership rule: Scheduled, Published or Deprecated at t, still in force at t − extend, or revoked.
func Members(rs []Record, t timex.Instant, extend timex.Duration) []Record {
	var out []Record
	for _, r := range SortAsc(rs) {
		switch StateAt(rs, r, t) {
		case Scheduled, Published, Deprecated:
			out = append(out, r)
		default:
			// An outgoing version stays listed for lease_margin + clock_skew so clients syncing inside the lease keep it.
			if r.Revoked() || InForce(rs, r, t, extend) {
				out = append(out, r)
			}
		}
	}
	return out
}

// Build assembles the listing subject of namespace ns at t with sequence seq; extend is lease_margin + clock_skew.
func Build(ns string, rs []Record, t timex.Instant, seq uint64, extend timex.Duration) ListingSubject {
	return ListingSubject{ID: ns + "/versions", Namespace: ns, Sequence: seq, Versions: Members(rs, t, extend)}
}

// Accepted is the continuity state kept by the client: last sequence, its bytes digest and known records.
type Accepted struct {
	Sequence uint64            `json:"sequence"`
	Digest   ni.Digest         `json:"digest"`
	Raw      []byte            `json:"raw"`
	Known    map[string]Record `json:"known"`
}

// CheckContinuity applies S4, S5 and S6; identical reports a re-served listing with the same bytes.
func CheckContinuity(prev *Accepted, next ListingSubject, raw []byte) (identical bool, err *codes.Error) {
	if prev == nil {
		return false, nil
	}
	switch {
	case next.Sequence < prev.Sequence:
		return false, codes.New(codes.SyncRollback, "sequence %d is below accepted %d", next.Sequence, prev.Sequence)
	case next.Sequence == prev.Sequence && !bytes.Equal(raw, prev.Raw):
		return false, codes.New(codes.SyncSequenceConflict, "sequence %d served with different bytes", next.Sequence)
	case next.Sequence == prev.Sequence:
		return true, nil
	}
	byVersion := map[string]Record{}
	for _, r := range next.Versions {
		byVersion[r.Version.String()] = r
	}
	for v, k := range prev.Known {
		if k.RevokedFrom == nil {
			continue
		}
		n, ok := byVersion[v]
		if !ok || n.RevokedFrom == nil {
			return false, codes.New(codes.SyncRevocationDropped, "%s lost its revoked_from", v)
		}
	}
	for v, n := range byVersion {
		k, ok := prev.Known[v]
		if !ok {
			continue
		}
		if !k.SameDates(n) || (k.RevokedFrom != nil && *k.RevokedFrom != *n.RevokedFrom) {
			return false, codes.New(codes.SyncDatesChanged, "dates of %s changed", v)
		}
	}
	return false, nil
}

// Merge returns the known records updated with the records of a newly accepted listing.
func Merge(known map[string]Record, l ListingSubject) map[string]Record {
	out := map[string]Record{}
	for k, v := range known {
		out[k] = v
	}
	for _, r := range l.Versions {
		out[r.Version.String()] = r
	}
	return out
}

// KnownSlice returns the known records ordered by version.
func KnownSlice(known map[string]Record) []Record {
	out := make([]Record, 0, len(known))
	for _, r := range known {
		out = append(out, r)
	}
	return SortAsc(out)
}

// NewRevocations returns the versions whose revoked_from appears for the first time in l.
func NewRevocations(prev map[string]Record, l ListingSubject) []semver.Version {
	var out []semver.Version
	for _, r := range l.Versions {
		if r.RevokedFrom == nil {
			continue
		}
		if k, ok := prev[r.Version.String()]; !ok || k.RevokedFrom == nil {
			out = append(out, r.Version)
		}
	}
	return out
}
