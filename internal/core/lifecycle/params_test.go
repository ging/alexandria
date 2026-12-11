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

// Tests of lifecycle parameter decoding: partial objects keep the defaults and unknown fields are rejected.
// An unknown field such as a top-level ttl would otherwise be ignored and the default used silently.
package lifecycle

import (
	"testing"

	"github.com/ging/alexandria/internal/core/timex"
)

func TestParseOverKeepsDefaultsOfAbsentFields(t *testing.T) {
	p, err := ParseOver(Defaults(), []byte(`{"freshness":{"ttl":"PT4M"},"grace_window":"P10D"}`))
	if err != nil || p.Freshness.TTL != 4*timex.Minute || p.GraceWindow != 10*timex.Day || p.PropagationWindow != Defaults().PropagationWindow {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestParseOverRejectsUnknownField(t *testing.T) {
	if _, err := ParseOver(Defaults(), []byte(`{"ttl":"PT4M"}`)); err == nil {
		t.Fatal("a top-level ttl was accepted")
	}
}

func TestParseOverRejectsUnknownNestedField(t *testing.T) {
	if _, err := ParseOver(Defaults(), []byte(`{"freshness":{"tll":"PT4M"}}`)); err == nil {
		t.Fatal("an unknown freshness field was accepted")
	}
}
