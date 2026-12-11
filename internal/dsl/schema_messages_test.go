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

// Tests of syntax findings: a document is checked against the schema of its kind, and pattern errors read as rules.
// They keep a typo or a 0.x version to one finding that names the field, instead of a failed oneOf.
package dsl

import (
	"strings"
	"testing"
)

// syntaxFindings loads one source and returns its findings.
func syntaxFindings(src string) Findings {
	_, fs := Load(Source{Name: "s.yaml", Data: []byte(src)})
	return fs
}

func TestUnknownFieldIsOneFindingOnItsPath(t *testing.T) {
	fs := syntaxFindings(string(colors(t, "actions: closed", "action: closed").Data))
	if len(fs) != 1 || fs[0].Path != "/rules" || !strings.Contains(fs[0].Message, "'action' not allowed") || fs[0].Phase != PhaseSyntax {
		t.Fatalf("got %v", fs)
	}
}

func TestMajorZeroReadsAsARule(t *testing.T) {
	fs := syntaxFindings(string(colors(t, "  version: 1.0.0\n", "  version: 0.1.0\n").Data))
	if len(fs) != 1 || fs[0].Path != "/profile/version" || !strings.Contains(fs[0].Message, "0.x is not allowed") {
		t.Fatalf("got %v", fs)
	}
}

func TestUnknownKindIsOneFinding(t *testing.T) {
	fs := syntaxFindings("dsl: alexandria.profiles/v1\nkind: Banana\n")
	if len(fs) != 1 || fs[0].Path != "/kind" {
		t.Fatalf("got %v", fs)
	}
}

func TestFindingStringCarriesThePhase(t *testing.T) {
	fs := syntaxFindings("dsl: alexandria.profiles/v1\nkind: Banana\n")
	if !strings.HasPrefix(fs[0].String(), "error   syntax     SCHEMA") {
		t.Fatalf("got %q", fs[0].String())
	}
}
