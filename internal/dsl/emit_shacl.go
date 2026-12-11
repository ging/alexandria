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

// Package dsl provides the emitter of shapes.ttl following §13.3: declared profile, closed action and left-operand lists, deprecation warnings and one shape per signature.
// Every constraint carries its own sh:message and mirrors a rule of schema.json, so both artefacts give the same verdict on the expanded graph.
package dsl

import "strings"

// ruleTargets are the properties whose objects are rules.
const ruleTargets = "sh:targetObjectsOf odrl:permission, odrl:prohibition, odrl:obligation, odrl:duty"

// policyTargets select policy nodes: by class and as subjects of a rule property.
const policyTargets = "sh:targetClass odrl:Policy, odrl:Set, odrl:Offer, odrl:Agreement ;\n  sh:targetSubjectsOf odrl:permission, odrl:prohibition, odrl:obligation"

// coreActions are the two ODRL Core actions, always allowed and reported as ignored.
var coreActions = []string{"odrl:use", "odrl:transfer"}

// jsonNativeTypes are XSD datatypes that JSON-LD 1.1 expands from native JSON scalars without @type coercion.
var jsonNativeTypes = map[string]bool{
	"xsd:string": true, "xsd:integer": true, "xsd:decimal": true,
	"xsd:double": true, "xsd:float": true, "xsd:boolean": true,
}

// shapesNS is the namespace of the generated shapes.
func shapesNS(ix *Index) string { return strings.TrimRight(ix.P.Profile.BaseURL, "/") + "/shapes#" }

// emitShapes renders shapes.ttl.
func emitShapes(ix *Index) []byte {
	pre := map[string]string{"sh": "http://www.w3.org/ns/shacl#", "odrl": Reserved["odrl"], "xsd": Reserved["xsd"], "gen": shapesNS(ix)}
	for k, v := range ix.P.Namespaces {
		pre[k] = v
	}
	t := newTurtle(pre)
	emitProfileShape(t, ix)
	actions := refsOf(t, ix.OfKind("action", true))
	if ix.P.Rules.ActionsClosed() {
		t.raw("gen:ActionShape a sh:NodeShape ;\n  " + ruleTargets + " ;\n" +
			"  sh:property [ sh:path odrl:action ; sh:minCount 1 ; sh:maxCount 1 ; sh:nodeKind sh:IRI ;\n" +
			"    sh:message \"Action not allowed by profile " + ix.Token() + ".\" ;\n" +
			"    sh:in " + list(append(append([]string{}, actions...), coreActions...)) + " ] .\n\n")
		t.raw("gen:ActionCoreShape a sh:NodeShape ;\n  " + ruleTargets + " ;\n" +
			"  sh:property [ sh:path odrl:action ; sh:severity sh:Warning ;\n" +
			"    sh:message \"ODRL Core actions are ignored by profile " + ix.Token() + ".\" ;\n" +
			"    sh:not [ sh:in " + list(coreActions) + " ] ] .\n\n")
	}
	if ix.P.Rules.LeftOperandsClosed() {
		t.raw("gen:LeftOperandShape a sh:NodeShape ;\n  sh:targetSubjectsOf odrl:leftOperand ;\n" +
			"  sh:property [ sh:path odrl:leftOperand ; sh:minCount 1 ; sh:maxCount 1 ;\n" +
			"    sh:message \"LeftOperand not defined by profile " + ix.Token() + ".\" ;\n" +
			"    sh:in " + list(refsOf(t, ix.OfKind("left_operand", true))) + " ] .\n\n")
	}
	emitConstraintShape(t)
	emitDeprecated(t, ix, "action", "Action", ruleTargets, "odrl:action")
	emitDeprecated(t, ix, "left_operand", "LeftOperand", "sh:targetSubjectsOf odrl:leftOperand", "odrl:leftOperand")
	for _, e := range ix.Signed() {
		if e.Status != "retired" {
			emitSigShape(t, ix, e)
		}
	}
	return t.bytes()
}

// emitProfileShape requires a policy to declare the profile, by its id or its versioned IRI (same rule as schema.json).
func emitProfileShape(t *turtle, ix *Index) {
	id := ix.P.Profile.ID
	t.raw("gen:ProfileShape a sh:NodeShape ;\n  " + policyTargets + " ;\n" +
		"  sh:property [ sh:path odrl:profile ;\n" +
		"    sh:message \"Policy does not declare profile " + ix.Token() + ".\" ;\n" +
		"    sh:qualifiedValueShape [ sh:in " + list([]string{"<" + id + ">", "<" + id + "/" + ix.P.Profile.Version + ">"}) + " ] ;\n" +
		"    sh:qualifiedMinCount 1 ] .\n\n")
}

// emitConstraintShape requires an operator and a right operand or a reference on every atomic constraint (same rule as schema.json).
func emitConstraintShape(t *turtle) {
	t.raw("gen:ConstraintShape a sh:NodeShape ;\n  sh:targetSubjectsOf odrl:leftOperand ;\n" +
		"  sh:property [ sh:path odrl:operator ; sh:minCount 1 ;\n" +
		"    sh:message \"Constraint without operator.\" ] ;\n" +
		"  sh:message \"Constraint without rightOperand nor rightOperandReference.\" ;\n" +
		"  sh:or (\n    [ sh:path odrl:rightOperand ; sh:minCount 1 ]\n    [ sh:path odrl:rightOperandReference ; sh:minCount 1 ]\n  ) .\n\n")
}

// refsOf renders the IRIs of entries.
func refsOf(t *turtle, es []*Entry) []string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		out = append(out, t.ref(e.IRI))
	}
	return out
}

// emitDeprecated adds a Warning shape for deprecated terms of a kind (§13.3, status: deprecated).
func emitDeprecated(t *turtle, ix *Index, kind, name, target, path string) {
	var dep []*Entry
	for _, e := range ix.OfKind(kind, false) {
		if e.Status == "deprecated" {
			dep = append(dep, e)
		}
	}
	if len(dep) == 0 {
		return
	}
	t.raw("gen:Deprecated" + name + "Shape a sh:NodeShape ;\n  " + target + " ;\n" +
		"  sh:property [ sh:path " + path + " ; sh:severity sh:Warning ;\n" +
		"    sh:message \"Deprecated term of profile " + ix.Token() + ".\" ;\n" +
		"    sh:not [ sh:in " + list(refsOf(t, dep)) + " ] ] .\n\n")
}

// emitSigShape renders the shape of one signature.
func emitSigShape(t *turtle, ix *Index, e *Entry) {
	s := e.Signature
	values := ix.Values(s)
	var ops []string
	for _, o := range s.Operators {
		ops = append(ops, t.ref(operatorIRI(ix, o)))
	}
	ro := "sh:path odrl:rightOperand"
	if !s.AllowReference {
		ro += " ; sh:minCount 1"
	}
	if !s.HasSetOperator() {
		ro += " ; sh:maxCount 1"
	}
	switch {
	case s.Kind() == "iri":
		ro += " ; sh:nodeKind sh:IRI"
		if len(values) > 0 {
			var vs []string
			for _, v := range values {
				iri, _ := ix.Expand(v)
				vs = append(vs, t.ref(iri))
			}
			ro += " ; sh:in " + list(vs)
		}
	default:
		ro += " ; sh:nodeKind sh:Literal"
		if s.Datatype != "" {
			dt, _ := ix.Expand(s.Datatype)
			if re, ok := lexicalForms[s.Datatype]; ok && !jsonNativeTypes[s.Datatype] {
				ro += " ; sh:or ( [ sh:datatype " + t.ref(dt) + " ] [ sh:datatype xsd:string ; sh:pattern " + lit(re) + " ] )"
			} else {
				ro += " ; sh:datatype " + t.ref(dt)
			}
		}
		if len(values) > 0 {
			var vs []string
			for _, v := range values {
				vs = append(vs, lit(v))
			}
			ro += " ; sh:in " + list(vs)
		}
	}
	props := "      sh:property [ sh:path odrl:operator ; sh:minCount 1 ; sh:maxCount 1 ; sh:in " + list(ops) + " ] ;\n" +
		"      sh:property [ " + ro + " ]"
	if !s.AllowReference {
		props += " ;\n      sh:property [ sh:path odrl:rightOperandReference ; sh:maxCount 0 ]"
	}
	lo := t.ref(e.IRI)
	t.raw("gen:Sig_" + e.Alias + " a sh:NodeShape ;\n  sh:targetSubjectsOf odrl:leftOperand ;\n" +
		"  sh:message \"Constraint " + e.CURIE + ": signature not respected.\" ;\n" +
		"  sh:or (\n    [ sh:not [ sh:path odrl:leftOperand ; sh:hasValue " + lo + " ] ]\n    [\n" + props + "\n    ]\n  ) .\n\n")
}
