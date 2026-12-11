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

// Tests that the profile bundles under examples/ compile, so the documentation that embeds them stays runnable.
// Covers the GreenCity tutorial profiles, the breaking 2.0.0 against 1.0.0, and the reference examples (REQ-HUB-001).
package dsl

import (
	"os"
	"path/filepath"
	"testing"
)

// examplesDir is the repository directory of documented example bundles.
var examplesDir = filepath.Join("..", "..", "examples")

// exampleVendor is the vendored Dataspace Protocol copy the examples bind to.
var exampleVendor = FSVendor{FS: os.DirFS(filepath.Join("..", "..", "deploy", "vendor"))}

// example reads one example bundle as a compiler source.
func example(t *testing.T, rel string) Source {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(examplesDir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return Source{Name: rel, Data: b}
}

// compilesCleanly fails the test when a bundle has any error finding.
func compilesCleanly(t *testing.T, opt Options, src Source) {
	t.Helper()
	if r := Compile(opt, src); !r.OK() {
		t.Fatalf("%s: %v", src.Name, r.Findings.Errors())
	}
}

func TestExampleMobilityCompiles(t *testing.T) {
	compilesCleanly(t, Options{Vendor: exampleVendor}, example(t, "mobility/profile.yaml"))
}

func TestExampleMobilityBreakingReleaseIsAllowed(t *testing.T) {
	opt := Options{Vendor: exampleVendor, Previous: []Source{example(t, "mobility/profile.yaml")}}
	compilesCleanly(t, opt, example(t, "mobility/profile-2.0.0.yaml"))
}

func TestExampleParkingCompiles(t *testing.T) {
	compilesCleanly(t, Options{Vendor: exampleVendor}, example(t, "parking/profile.yaml"))
}

func TestExampleTransportBundleCompiles(t *testing.T) {
	compilesCleanly(t, Options{}, example(t, "transport/bundle.yaml"))
}
