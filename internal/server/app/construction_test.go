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

// Construction guarantee of F8 §8.6 on the server: the read side of vocabularies and /pub are built without the upstream fetcher.
// An internal test, so it can inspect the unexported dependencies (Part 4 M6, REQ-HUB-027).
package app

import "testing"

// fetcher is a non-nil UpstreamFetcher.
type fetcher struct{}

// Fetch never runs.
func (fetcher) Fetch(string, int64) ([]byte, string, error) { return nil, "", nil }

func TestReadSideHasNoFetcher(t *testing.T) {
	h := New(Deps{Fetcher: fetcher{}})
	if h.VocabReader.d.Fetcher != nil || h.Publication.d.Fetcher != nil || h.Authoring.reader.d.Fetcher != nil {
		t.Fatal("a read-only use case holds the upstream fetcher")
	}
	if h.Vocabularies.d.Fetcher == nil {
		t.Fatal("the write side lost the fetcher")
	}
}
