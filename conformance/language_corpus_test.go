// Runner of the language-neutral Profile Language corpus: compiles each case and compares its codes with expected.json.
// Also checks that every code of the language catalog has a case, except the self-check PARITY_MISMATCH (REQ-HUB-001).
package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/dsl"
)

// corpusDir is the root of the language corpus.
const corpusDir = "corpus/language"

// noCase lists the language codes that no input of a correct compiler raises.
var noCase = map[string]bool{"PARITY_MISMATCH": true}

// expected is the expected.json of a corpus case.
type expected struct {
	Errors   []string `json:"errors"`
	Warnings []string `json:"warnings"`
}

// readCase loads the sources, options and expectation of one corpus case.
func readCase(t *testing.T, dir string) ([]dsl.Source, dsl.Options, expected) {
	t.Helper()
	var opt dsl.Options
	var exp expected
	b, err := os.ReadFile(filepath.Join(dir, "bundle.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if p, err := os.ReadFile(filepath.Join(dir, "previous.yaml")); err == nil {
		opt.Previous = []dsl.Source{{Name: "previous.yaml", Data: p}}
	}
	if _, err := os.Stat(filepath.Join(dir, "vendor")); err == nil {
		opt.Vendor = dsl.FSVendor{FS: os.DirFS(filepath.Join(dir, "vendor"))}
	}
	if d, err := os.ReadFile(filepath.Join(dir, "previous-digests.json")); err == nil {
		if err := json.Unmarshal(d, &opt.PreviousDigests); err != nil {
			t.Fatal(err)
		}
	}
	e, err := os.ReadFile(filepath.Join(dir, "expected.json"))
	if err != nil || json.Unmarshal(e, &exp) != nil {
		t.Fatalf("expected.json: %v", err)
	}
	return []dsl.Source{{Name: "bundle.yaml", Data: b}}, opt, exp
}

// uniqueCodes returns the sorted distinct codes of the findings with a severity.
func uniqueCodes(fs dsl.Findings, sev string) []string {
	set := map[string]bool{}
	for _, f := range fs {
		if f.Severity == sev {
			set[f.Code] = true
		}
	}
	out := []string{}
	for c := range set {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}

func TestLanguageCorpus(t *testing.T) {
	dirs, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		t.Run(d.Name(), func(t *testing.T) {
			srcs, opt, exp := readCase(t, filepath.Join(corpusDir, d.Name()))
			r := dsl.Compile(opt, srcs...)
			if got := uniqueCodes(r.Findings, dsl.Error); !slices.Equal(got, exp.Errors) {
				t.Fatalf("errors %v, want %v\n%v", got, exp.Errors, r.Findings)
			}
			warns := uniqueCodes(r.Findings, dsl.Warning)
			for _, w := range exp.Warnings {
				if !slices.Contains(warns, w) {
					t.Errorf("warning %s missing in %v", w, warns)
				}
			}
		})
	}
}

func TestLanguageCorpusCoversTheCatalog(t *testing.T) {
	for c := range codes.Of(codes.CatalogLanguage) {
		_, err := os.Stat(filepath.Join(corpusDir, string(c), "expected.json"))
		switch {
		case noCase[string(c)] && err == nil:
			t.Errorf("%s is listed without a case but has one", c)
		case !noCase[string(c)] && err != nil:
			t.Errorf("%s has no corpus case", c)
		}
	}
}
