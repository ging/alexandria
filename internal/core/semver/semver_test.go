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

// Unit tests for SemVer parsing and precedence.
// Covers the ordering rules of SemVer 2.0.0 §11.
package semver

import "testing"

func TestParseRejectsInvalid(t *testing.T) {
	for _, s := range []string{"1.0", "01.0.0", "1.0.0-", "v1.0.0"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%s accepted", s)
		}
	}
}

func TestPrecedenceChain(t *testing.T) {
	chain := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0"}
	for i := 0; i+1 < len(chain); i++ {
		if !Less(MustParse(chain[i]), MustParse(chain[i+1])) {
			t.Errorf("%s should precede %s", chain[i], chain[i+1])
		}
	}
}

func TestBuildMetadataIgnored(t *testing.T) {
	if Compare(MustParse("1.0.0+a"), MustParse("1.0.0+b")) != 0 {
		t.Fatal("build metadata must not affect precedence")
	}
}
