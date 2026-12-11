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

// Shared fixtures of the server use-case tests: the in-memory hub, code extraction and listing decoding.
// Every T-HUB-* test of this package runs against testkit doubles, without HTTP nor SQLite (Part 4, M2).
package app_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/vc"
	"github.com/ging/alexandria/internal/server/app"
	"github.com/ging/alexandria/internal/testkit"
)

// t0 is the instant before the F6 publications.
const t0 = "2026-08-01T00:00:00Z"

// newHub returns an F6 hub with namespace demo and steward Sergio.
func newHub(t *testing.T) *testkit.Server { return testkit.NewServer(t, t0) }

// codeOf returns the code of a coded error, the first finding of a Findings, or "".
func codeOf(err error) codes.Code {
	var f app.Findings
	if errors.As(err, &f) {
		return f[0].Code
	}
	if ce, ok := codes.As(err); ok {
		return ce.Code
	}
	return ""
}

// listing decodes the current listing of demo.
func listing(t *testing.T, s *testkit.Server) vc.Credential[lifecycle.ListingSubject] {
	t.Helper()
	raw, err := s.Hub.Listing.Latest(testkit.NS)
	if err != nil {
		t.Fatal(err)
	}
	var c vc.Credential[lifecycle.ListingSubject]
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// versionsOf returns the versions of a listing subject.
func versionsOf(l lifecycle.ListingSubject) []string {
	var out []string
	for _, r := range l.Versions {
		out = append(out, r.Version.String())
	}
	return out
}

// propose creates a draft and proposes it as Sergio.
func propose(t *testing.T, s *testkit.Server, doc []byte) string {
	t.Helper()
	return s.Propose(t, doc)
}
