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

// Unit tests for ni: digests.
// Covers the RFC 6920 form and its URL segment (§2.5).
package ni

import "testing"

func TestSumAndSegmentRoundTrip(t *testing.T) {
	d := Sum([]byte("hello"))
	back, err := FromSegment(d.Segment())
	if err != nil || back != d || len(d.Hex()) != 64 {
		t.Fatalf("round trip failed: %s %v", d, err)
	}
}

func TestParseRejectsShortDigest(t *testing.T) {
	if _, err := Parse("ni:///sha-256;q3RkZmFrZWRpZ2VzdA"); err == nil {
		t.Fatal("short digest accepted")
	}
}
