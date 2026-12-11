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

// Catalog tests: the embedded catalogs equal spec/catalogs, and the Go constants of this package are Hub codes or LIFECYCLE_* language codes.
// Also checks that no code literal outside the catalogs appears in production packages.
package codes

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// constRe extracts the catalog constants declared in codes.go.
var constRe = regexp.MustCompile(`(?m)^\t[A-Za-z]+\s+Code\s+= "([A-Z0-9_]+)"$`)

func TestCatalogSizes(t *testing.T) {
	if n := len(Of(CatalogHub)); n != 72 {
		t.Errorf("hub catalog has %d codes, want 72", n)
	}
	if n := len(Of(CatalogLanguage)); n != 43 {
		t.Errorf("language catalog has %d codes, want 43", n)
	}
}

func TestEmbeddedCatalogsEqualSpec(t *testing.T) {
	for _, name := range []string{"hub-codes.tsv", "language-codes.tsv"} {
		a, err1 := os.ReadFile(name)
		b, err2 := os.ReadFile(filepath.Join("..", "..", "..", "spec", "catalogs", name))
		if err1 != nil || err2 != nil || string(a) != string(b) {
			t.Errorf("%s differs from spec/catalogs (%v, %v)", name, err1, err2)
		}
	}
}

func TestConstantsBelongToTheirCatalog(t *testing.T) {
	src, err := os.ReadFile("codes.go")
	if err != nil {
		t.Fatal(err)
	}
	m := constRe.FindAllStringSubmatch(string(src), -1)
	if len(m) != len(Of(CatalogHub))+8 {
		t.Fatalf("%d constants for %d hub codes plus 8 LIFECYCLE_* codes", len(m), len(Of(CatalogHub)))
	}
	for _, c := range m {
		e, ok := Lookup(Code(c[1]))
		want := CatalogHub
		if strings.HasPrefix(c[1], "LIFECYCLE_") {
			want = CatalogLanguage
		}
		if !ok || e.Catalog != want {
			t.Errorf("constant %s: catalog %q, want %q", c[1], e.Catalog, want)
		}
	}
}

func TestNoCodeLiteralOutsideCatalog(t *testing.T) {
	lit := regexp.MustCompile(`"((?:API|NS|STEWARD|VOCAB|RELEASE|SIGNER|DATES|LIFECYCLE|CONFIG|RULES|RULE|SYNC|DID|CLIENT|NO|MESSAGE|CONTEXT|VERDICT|ROUTE|AGREEMENT|AUDIT|CLOCK)_[A-Z0-9_]+)"`)
	root := filepath.Join("..", "..", "..")
	_ = filepath.Walk(filepath.Join(root, "internal"), func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "codes.go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		for _, m := range lit.FindAllStringSubmatch(string(b), -1) {
			if _, ok := Lookup(Code(m[1])); !ok {
				t.Errorf("%s uses %s, which is not in the catalog", p, m[1])
			}
		}
		return nil
	})
}
