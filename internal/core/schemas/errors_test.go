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

// Tests that Errors reports one specific leaf per mistake instead of every failed alternative.
// Covers the json-schema findings the edge evaluator copies into verdicts and reason arrays.
package schemas

import (
	"strings"
	"testing"
)

// operandSchema accepts an operand either as an object with an enumerated @id or as an array of them.
const operandSchema = `{"type":"object","properties":{"operand":{"anyOf":[
 {"type":"object","properties":{"@id":{"enum":["a","b"]}}},
 {"type":"array"}]}}}`

// actionSchema enumerates more values than an enum message lists.
const actionSchema = `{"type":"object","properties":{"action":{"enum":["a","b","c","d","e","f","g","h"]}}}`

// mustCompile compiles a schema literal or fails the test.
func mustCompile(t *testing.T, src string) *Schema {
	t.Helper()
	s, err := Compile([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestErrorsFollowTheClosestAlternative(t *testing.T) {
	got := mustCompile(t, operandSchema).Errors([]byte(`{"operand":{"@id":"z"}}`))
	if len(got) != 1 || got[0].Path != "/operand/@id" {
		t.Fatalf("want one leaf at /operand/@id, got %+v", got)
	}
}

func TestErrorsShortenLongEnums(t *testing.T) {
	got := mustCompile(t, actionSchema).Errors([]byte(`{"action":"z"}`))
	if len(got) != 1 || !strings.Contains(got[0].Message, "(8 allowed values)") || strings.Contains(got[0].Message, "'h'") {
		t.Fatalf("want a shortened enum message, got %+v", got)
	}
}

func TestErrorsValidDocumentHasNone(t *testing.T) {
	if got := mustCompile(t, actionSchema).Errors([]byte(`{"action":"a"}`)); got != nil {
		t.Fatalf("want nil, got %+v", got)
	}
}
