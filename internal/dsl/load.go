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

// Package dsl is the loader of YAML streams restricted to the JSON data model, and the syntax phase against the normative schema.
// Rejects anchors, aliases and explicit tags, and remembers the line of every JSON pointer for findings (§6, syntax phase).
package dsl

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/ging/alexandria/internal/core/schemas"
	"gopkg.in/yaml.v3"
)

//go:embed schema.json
var schemaJSON []byte

// SchemaJSON returns the normative schema used for syntax.
func SchemaJSON() []byte { return schemaJSON }

// Compiling the full schema at init fails fast if the embedded normative schema is invalid.
var _ = mustCompile(schemaJSON)

// headSchema checks only dsl and kind, for documents whose kind is not a known one.
var headSchema = kindSchema("")

// kindSchemas validate a document whose kind is known against that kind alone, so errors name its fields instead of a failed oneOf.
var kindSchemas = map[string]*schemas.Schema{KindOdrlProfile: kindSchema(KindOdrlProfile), KindSpaceProfile: kindSchema(KindSpaceProfile)}

// kindSchema derives the schema of one kind by replacing the root oneOf with a reference to that kind; "" keeps only the head checks.
func kindSchema(kind string) *schemas.Schema {
	var root map[string]any
	if err := json.Unmarshal(schemaJSON, &root); err != nil {
		panic(fmt.Sprintf("dsl: schema: %v", err))
	}
	delete(root, "oneOf")
	root["$id"] = strings.TrimSuffix(fmt.Sprint(root["$id"]), ".json") + "-" + strings.ToLower(kind+"head") + ".json"
	if kind != "" {
		root["allOf"] = []any{map[string]any{"$ref": "#/$defs/" + kind}}
	}
	b, _ := json.Marshal(root)
	return mustCompile(b)
}

// mustCompile compiles the embedded schema once.
func mustCompile(b []byte) *schemas.Schema {
	s, err := schemas.Compile(b)
	if err != nil {
		panic(fmt.Sprintf("dsl: schema: %v", err))
	}
	return s
}

// Source is one named input file.
type Source struct {
	Name string
	Data []byte
}

// Load parses every YAML document of every source and runs syntax.
func Load(srcs ...Source) ([]*Document, Findings) {
	var docs []*Document
	var fs Findings
	for _, src := range srcs {
		dec := yaml.NewDecoder(bytes.NewReader(src.Data))
		for i := 1; ; i++ {
			var n yaml.Node
			err := dec.Decode(&n)
			if errors.Is(err, io.EOF) {
				break
			}
			d := &Document{Name: src.Name, Index: i, Lines: map[string]int{}}
			if err != nil {
				fs.add(d, PhaseSyntax, Error, CodeYAML, "", "%v", err)
				break
			}
			v, err := toJSON(&n, "", d.Lines)
			if err != nil {
				fs.add(d, PhaseSyntax, Error, CodeYAML, "", "%v", err)
				continue
			}
			d.JSON, _ = json.Marshal(v)
			d.Source = src.Data
			if f := schemaFindings(d); len(f) > 0 {
				fs = append(fs, f...)
				continue
			}
			if err := decodeTyped(d); err != nil {
				fs.add(d, PhaseSyntax, Error, CodeSchema, "", "%v", err)
				continue
			}
			docs = append(docs, d)
		}
	}
	return docs, fs
}

// schemaFindings validates a document against the schema of its kind, or only its head (dsl, kind) when the kind is unknown.
func schemaFindings(d *Document) Findings {
	s := headSchema
	var head struct{ Kind string }
	if json.Unmarshal(d.JSON, &head) == nil && kindSchemas[head.Kind] != nil {
		s = kindSchemas[head.Kind]
	}
	var fs Findings
	for _, l := range s.Errors(d.JSON) {
		fs.add(d, PhaseSyntax, Error, CodeSchema, l.Path, "%s", readablePattern(l.Message))
	}
	return fs
}

// patternNames names the value forms of the language schema, so a pattern mismatch reads as a rule instead of a regular expression.
var patternNames = map[string]string{
	`^[1-9][0-9]*\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`:   "a SemVer version with major version 1 or more (0.x is not allowed)",
	`^=?[1-9][0-9]*\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`: "an exact SemVer version (=X.Y.Z) with major version 1 or more",
	`^[A-Za-z][A-Za-z0-9_-]*:[A-Za-z0-9_.-]+$`:                                               "a CURIE (prefix:local)",
	`^https?://\S+$`:          "an absolute http(s) IRI",
	`^https?://\S+[#/]$`:      "a namespace IRI ending in # or /",
	`^[A-Za-z][A-Za-z0-9_]*$`: "a local identifier (letters, digits and _)",
	`^P(?=[0-9]|T[0-9])([0-9]+D)?(T([0-9]+H)?([0-9]+M)?([0-9]+S)?)?$`: "an ISO 8601 duration in days, hours, minutes and seconds (P1D, PT12H)",
}

// patternMismatch matches the validator's pattern message: 'value' does not match pattern 'regexp'.
var patternMismatch = regexp.MustCompile(`^('.*') does not match pattern '(.*)'$`)

// readablePattern rewrites a pattern mismatch on a known form as the rule it expresses; the validator quotes backslashes twice.
func readablePattern(msg string) string {
	m := patternMismatch.FindStringSubmatch(msg)
	if m == nil {
		return msg
	}
	if name, ok := patternNames[strings.ReplaceAll(m[2], `\\`, `\`)]; ok {
		return m[1] + " is not " + name
	}
	return msg
}

// decodeTyped fills the typed view of a schema-valid document.
func decodeTyped(d *Document) error {
	var head struct{ Kind string }
	if err := json.Unmarshal(d.JSON, &head); err != nil {
		return err
	}
	d.Kind = head.Kind
	switch head.Kind {
	case KindOdrlProfile:
		d.Odrl = &OdrlProfile{}
		return json.Unmarshal(d.JSON, d.Odrl)
	case KindSpaceProfile:
		d.Space = &SpaceProfile{}
		return json.Unmarshal(d.JSON, d.Space)
	}
	return fmt.Errorf("unsupported kind %q", head.Kind)
}

// toJSON converts a YAML node into a JSON-model value, recording lines by JSON pointer.
func toJSON(n *yaml.Node, ptr string, lines map[string]int) (any, error) {
	if n.Kind == yaml.DocumentNode {
		if len(n.Content) == 0 {
			return nil, errors.New("empty document")
		}
		return toJSON(n.Content[0], ptr, lines)
	}
	lines[ptr] = n.Line
	switch {
	case n.Anchor != "":
		return nil, fmt.Errorf("line %d: anchors are not allowed", n.Line)
	case n.Kind == yaml.AliasNode:
		return nil, fmt.Errorf("line %d: aliases are not allowed", n.Line)
	case n.Style&yaml.TaggedStyle != 0:
		return nil, fmt.Errorf("line %d: explicit tags are not allowed", n.Line)
	}
	switch n.Kind {
	case yaml.MappingNode:
		out := map[string]any{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Kind != yaml.ScalarNode || (k.Tag != "!!str" && k.Tag != "!!int" && k.Tag != "!!bool") {
				return nil, fmt.Errorf("line %d: mapping keys must be strings", k.Line)
			}
			if _, dup := out[k.Value]; dup {
				return nil, fmt.Errorf("line %d: duplicate key %q", k.Line, k.Value)
			}
			v, err := toJSON(n.Content[i+1], ptr+"/"+escapePtr(k.Value), lines)
			if err != nil {
				return nil, err
			}
			out[k.Value] = v
		}
		return out, nil
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for i, c := range n.Content {
			v, err := toJSON(c, ptr+"/"+strconv.Itoa(i), lines)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	return scalar(n)
}

// scalar converts a YAML scalar; timestamps stay as their text, as in the JSON model.
func scalar(n *yaml.Node) (any, error) {
	switch n.Tag {
	case "!!null":
		return nil, nil
	case "!!bool":
		return n.Value == "true", nil
	case "!!int":
		i, err := strconv.ParseInt(n.Value, 0, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n.Line, err)
		}
		return i, nil
	case "!!float":
		f, err := strconv.ParseFloat(n.Value, 64)
		if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
			return nil, fmt.Errorf("line %d: %q is not a JSON number", n.Line, n.Value)
		}
		return f, nil
	}
	return n.Value, nil
}

// escapePtr escapes a key for a JSON pointer (RFC 6901).
func escapePtr(k string) string { return strings.NewReplacer("~", "~0", "/", "~1").Replace(k) }
