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
