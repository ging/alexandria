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

// Tests for the date table of §3.3.2, the approval and revocation invariants, states (§3.3.3) and in-force sets (§4.6).
// Named T-* tests realise REQ-HUB-005, REQ-HUB-006, REQ-HUB-007, REQ-HUB-009, REQ-HUB-014, REQ-CLI-009 and REQ-SYS-007.
package lifecycle

import (
	"math/rand"
	"testing"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/semver"
	"github.com/ging/alexandria/internal/core/timex"
)

// at parses an instant fixture.
func at(s string) timex.Instant { return timex.MustInstant(s) }

// ptr returns a pointer to v.
func ptr[T any](v T) *T { return &v }

// f6 returns the two records of the F6 example.
func f6() []Record {
	return []Record{
		{Version: semver.MustParse("1.0.0"), Class: Initial, PublishedAt: at("2026-09-01T10:00:00Z"), NewContentFrom: at("2026-09-01T10:00:00Z"), EnforcedFrom: at("2026-09-01T10:00:00Z")},
		{Version: semver.MustParse("2.0.0"), Class: Breaking, PublishedAt: at("2026-10-01T10:00:00Z"), NewContentFrom: at("2026-10-03T10:00:00Z"), EnforcedFrom: at("2026-11-02T10:00:00Z")},
	}
}

// approval builds a default approval of version v with class c at P.
func approval(v string, c Class, p string) Approval {
	return Approval{Version: semver.MustParse(v), Class: c, P: at(p), Params: Defaults()}
}

// codeOf returns the code of a coded error or an empty code.
func codeOf(e *codes.Error) codes.Code {
	if e == nil {
		return ""
	}
	return e.Code
}

// versions renders an in-force set as version strings.
func versions(rs []Record) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.Version.String())
	}
	return out
}

func TestT_HUB_005_Row1_InitialEnforcedAtNewContent(t *testing.T) {
	r, err := Plan(approval("1.0.0", Initial, "2026-09-01T10:00:00Z"), nil)
	if err != nil || r.NewContentFrom != at("2026-09-01T10:00:00Z") || r.EnforcedFrom != r.PublishedAt {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestT_HUB_005_Row2_CompatibleInheritsOpenIGW(t *testing.T) {
	r, err := Plan(approval("2.1.0", Compatible, "2026-10-10T10:00:00Z"), f6())
	if err != nil || r.EnforcedFrom != at("2026-11-02T10:00:00Z") {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestT_HUB_005_Row2_CompatibleAfterIGWUsesNewContent(t *testing.T) {
	r, err := Plan(approval("2.1.0", Compatible, "2026-11-10T10:00:00Z"), f6())
	if err != nil || r.EnforcedFrom != at("2026-11-12T10:00:00Z") {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestT_HUB_005_Row3_GraceOnCompatible(t *testing.T) {
	a := approval("1.1.0", Compatible, "2026-09-10T10:00:00Z")
	a.Grace = ptr(10 * timex.Day)
	if _, err := Plan(a, f6()[:1]); codeOf(err) != codes.DatesGraceOnCompatible {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_005_Row3_GraceOnInitial(t *testing.T) {
	a := approval("1.0.0", Initial, "2026-09-01T10:00:00Z")
	a.Grace = ptr(10 * timex.Day)
	if _, err := Plan(a, nil); codeOf(err) != codes.DatesGraceOnCompatible {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_005_Row4_BreakingDefaultGrace(t *testing.T) {
	r, err := Plan(approval("2.0.0", Breaking, "2026-10-01T10:00:00Z"), f6()[:1])
	if err != nil || r.EnforcedFrom != at("2026-11-02T10:00:00Z") {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestT_HUB_005_Row5_BreakingGraceAtMinimum(t *testing.T) {
	a := approval("2.0.0", Breaking, "2026-10-01T10:00:00Z")
	a.Grace = ptr(7 * timex.Day)
	if r, err := Plan(a, f6()[:1]); err != nil || r.EnforcedFrom.Sub(r.NewContentFrom) != 7*timex.Day {
		t.Fatalf("got %+v %v", r, err)
	}
}

func TestT_HUB_005_Row6_BreakingGraceTooShort(t *testing.T) {
	a := approval("2.0.0", Breaking, "2026-10-01T10:00:00Z")
	a.Grace = ptr(3 * timex.Day)
	if _, err := Plan(a, f6()[:1]); codeOf(err) != codes.DatesGraceTooShort {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_005_Row6_OneSecondBelowMinimum(t *testing.T) {
	a := approval("2.0.0", Breaking, "2026-10-01T10:00:00Z")
	a.Grace = ptr(7*timex.Day - timex.Second)
	if _, err := Plan(a, f6()[:1]); codeOf(err) != codes.DatesGraceTooShort {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_005_BreakingAlwaysHasMinimumGrace(t *testing.T) {
	for _, g := range []*timex.Duration{nil, ptr(7 * timex.Day), ptr(40 * timex.Day)} {
		a := approval("2.0.0", Breaking, "2026-10-01T10:00:00Z")
		a.Grace = g
		if r, err := Plan(a, f6()[:1]); err == nil && r.EnforcedFrom.Sub(r.NewContentFrom) < a.Params.MinGraceWindow {
			t.Fatalf("grace %v gives a coexistence below the minimum", g)
		}
	}
}

func TestT_HUB_006_Date1NonMonotonic(t *testing.T) {
	a := approval("3.0.0", Breaking, "2026-10-05T10:00:00Z")
	a.Grace = ptr(7 * timex.Day)
	x, _ := Plan(a, f6())
	if err := CheckApproval(x, f6(), Defaults()); codeOf(err) != codes.DatesNonMonotonic {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_006_Date2TooManyVersions(t *testing.T) {
	p := Defaults()
	p.MaxConcurrentVersions = 2
	a := approval("2.1.0", Compatible, "2026-10-05T10:00:00Z")
	x, _ := Plan(a, f6())
	if err := CheckApproval(x, f6(), p); codeOf(err) != codes.DatesTooManyVersions {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_006_F6ApprovalPasses(t *testing.T) {
	x, _ := Plan(approval("2.0.0", Breaking, "2026-10-01T10:00:00Z"), f6()[:1])
	if err := CheckApproval(x, f6()[:1], Defaults()); err != nil {
		t.Fatal(err)
	}
}

// revocation builds a revocation request of v at R with the default propagation window.
func revocation(v, r string) Revocation {
	return Revocation{Version: semver.MustParse(v), R: at(r), Justification: "superseded", PW: 2 * timex.Day}
}

func TestT_HUB_014_DefaultRevokedFrom(t *testing.T) {
	rf, err := CheckRevocation(revocation("1.0.0", "2026-11-10T00:00:00Z"), f6())
	if err != nil || rf != at("2026-11-12T00:00:00Z") {
		t.Fatalf("got %s %v", rf, err)
	}
}

func TestT_HUB_014_Rev1AlreadyRevoked(t *testing.T) {
	rs := f6()
	rs[0].RevokedFrom = ptr(at("2026-11-12T00:00:00Z"))
	if _, err := CheckRevocation(revocation("1.0.0", "2026-11-13T00:00:00Z"), rs); codeOf(err) != codes.DatesAlreadyRevoked {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_014_Rev2JustificationRequired(t *testing.T) {
	in := revocation("1.0.0", "2026-11-10T00:00:00Z")
	in.Justification = " "
	if _, err := CheckRevocation(in, f6()); codeOf(err) != codes.DatesJustificationRequired {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_014_Rev3TooEarly(t *testing.T) {
	in := revocation("1.0.0", "2026-11-10T00:00:00Z")
	in.RevokedFrom = ptr(at("2026-11-11T00:00:00Z"))
	if _, err := CheckRevocation(in, f6()); codeOf(err) != codes.DatesRevocationTooEarly {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_014_Rev4LeavesNoHead(t *testing.T) {
	if _, err := CheckRevocation(revocation("1.0.0", "2026-09-10T00:00:00Z"), f6()[:1]); codeOf(err) != codes.DatesRevokeLeavesNoHead {
		t.Fatalf("got %v", err)
	}
}

func TestT_HUB_009_F6StatesOfFirstVersion(t *testing.T) {
	rs := f6()
	cases := map[string]State{
		"2026-09-01T09:59:59Z": Scheduled, "2026-09-01T10:00:00Z": Published, "2026-10-03T09:59:59Z": Published, "2026-10-03T10:00:00Z": Deprecated,
		"2026-11-02T09:59:59Z": Deprecated, "2026-11-02T10:00:00Z": Retired,
	}
	for ts, want := range cases {
		if got := StateAt(rs, rs[0], at(ts)); got != want {
			t.Errorf("%s: got %s want %s", ts, got, want)
		}
	}
}

func TestT_HUB_009_MembershipFollowsStates(t *testing.T) {
	rs := f6()
	if got := versions(Members(rs, at("2026-11-01T00:00:00Z"), 15*timex.Second)); len(got) != 2 {
		t.Fatalf("IGW: got %v", got)
	}
	if got := versions(Members(rs, at("2026-11-05T00:00:00Z"), 15*timex.Second)); len(got) != 1 || got[0] != "2.0.0" {
		t.Fatalf("after retirement: got %v", got)
	}
	rs[0].RevokedFrom = ptr(at("2026-11-12T00:00:00Z"))
	if got := versions(Members(rs, at("2026-11-20T00:00:00Z"), 15*timex.Second)); len(got) != 2 {
		t.Fatalf("revoked versions stay listed: got %v", got)
	}
}

func TestT_HUB_009_OutgoingVersionStaysListedDuringLease(t *testing.T) {
	rs := f6()
	if got := versions(Members(rs, at("2026-11-02T10:00:14Z"), 15*timex.Second)); len(got) != 2 {
		t.Fatalf("inside lease + skew: got %v", got)
	}
	if got := versions(Members(rs, at("2026-11-02T10:00:15Z"), 15*timex.Second)); len(got) != 1 {
		t.Fatalf("after lease + skew: got %v", got)
	}
}

func TestT_HUB_009_SupersededAfterCompatible(t *testing.T) {
	rs := []Record{
		{Version: semver.MustParse("1.0.0"), Class: Initial, PublishedAt: at("2026-09-01T10:00:00Z"), NewContentFrom: at("2026-09-01T10:00:00Z"), EnforcedFrom: at("2026-09-01T10:00:00Z")},
		{Version: semver.MustParse("1.1.0"), Class: Compatible, PublishedAt: at("2026-09-08T10:00:00Z"), NewContentFrom: at("2026-09-10T10:00:00Z"), EnforcedFrom: at("2026-09-10T10:00:00Z")},
	}
	if got := StateAt(rs, rs[0], at("2026-09-10T10:00:00Z")); got != Superseded {
		t.Fatalf("got %s", got)
	}
}

func TestT_HUB_009_RevokedRowWins(t *testing.T) {
	rs := f6()
	rs[1].RevokedFrom = ptr(at("2026-10-02T00:00:00Z"))
	if got := StateAt(rs, rs[1], at("2026-10-02T00:00:00Z")); got != Revoked {
		t.Fatalf("got %s", got)
	}
	if got := StateAt(rs, rs[0], at("2026-12-01T00:00:00Z")); got != Published {
		t.Fatalf("revoked successor before enforcement must not retire 1.0.0: got %s", got)
	}
}

func TestT_CLI_009_BoundariesWithLease(t *testing.T) {
	rs, l := f6(), 10*timex.Second
	cases := map[string]int{
		"2026-10-03T09:59:49Z": 1, "2026-10-03T09:59:50Z": 2, "2026-10-03T09:59:51Z": 2,
		"2026-11-02T10:00:09Z": 2, "2026-11-02T10:00:10Z": 1, "2026-11-02T10:00:11Z": 1,
	}
	for ts, want := range cases {
		if got := InForceSet(rs, at(ts), l); len(got) != want {
			t.Errorf("%s: got %v want %d versions", ts, versions(got), want)
		}
	}
}

func TestT_CLI_009_RevocationBoundaryWithLease(t *testing.T) {
	rs := f6()
	rs[1].RevokedFrom = ptr(at("2026-12-01T00:00:00Z"))
	if got := InForceSet(rs, at("2026-12-01T00:00:09Z"), 10); len(got) == 0 || got[0].Version.String() != "2.0.0" {
		t.Fatalf("revocation must apply after L: got %v", versions(got))
	}
	if got := InForceSet(rs, at("2026-12-01T00:00:10Z"), 10); len(got) != 0 {
		t.Fatalf("revocation not applied at rf+L: got %v", versions(got))
	}
}

func TestT_SYS_007_ContractOnlyAfterEnforcedPlusLease(t *testing.T) {
	rs := f6()
	for ts := at("2026-11-02T09:59:00Z"); ts < at("2026-11-02T10:01:00Z"); ts++ {
		contracted := len(InForceSet(rs, ts, 10)) == 1
		if contracted != (ts >= at("2026-11-02T10:00:10Z")) {
			t.Fatalf("contraction at %s is %v", ts, contracted)
		}
	}
}

func TestEndIsSunsetOfSuccessor(t *testing.T) {
	if got := End(f6(), semver.MustParse("1.0.0")); int64(got) != 1793613600 {
		t.Fatalf("got %d", got)
	}
	if End(f6(), semver.MustParse("2.0.0")) != timex.Never {
		t.Fatal("head must have no sunset")
	}
}

// randomRecords builds a plausible random history of n versions with monotonic dates.
func randomRecords(r *rand.Rand, n int) []Record {
	var out []Record
	t := at("2026-01-01T00:00:00Z")
	var lastEF timex.Instant
	for i := 0; i < n; i++ {
		t = t.Add(timex.Duration(r.Intn(40)+1) * timex.Day)
		nc := t.Add(2 * timex.Day)
		ef := nc.Add(timex.Duration(r.Intn(3)) * 10 * timex.Day)
		if ef < lastEF {
			ef = lastEF
		}
		lastEF = ef
		c := []Class{Compatible, Breaking}[r.Intn(2)]
		if i == 0 {
			c, nc, ef = Initial, t, t
			lastEF = ef
		}
		rec := Record{Version: semver.Version{Major: uint64(i + 1)}, Class: c, PublishedAt: t, NewContentFrom: nc, EnforcedFrom: ef}
		if r.Intn(5) == 0 {
			rec.RevokedFrom = ptr(nc.Add(timex.Duration(r.Intn(60)) * timex.Day))
		}
		out = append(out, rec)
	}
	return out
}

func TestStateAtPropertiesHeadPublishedOthersDeprecated(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for iter := 0; iter < 300; iter++ {
		rs := randomRecords(r, 1+r.Intn(5))
		ts := at("2026-01-01T00:00:00Z").Add(timex.Duration(r.Intn(400)) * timex.Day)
		set := InForceSet(rs, ts, 0)
		for i, v := range set {
			want := Deprecated
			if i == 0 {
				want = Published
			}
			if got := StateAt(rs, v, ts); got != want {
				t.Fatalf("iter %d %s at %s: got %s want %s", iter, v.Version, ts, got, want)
			}
		}
		for _, v := range rs {
			s := StateAt(rs, v, ts)
			inSet := InForce(rs, v, ts, 0)
			if inSet != (s == Published || s == Deprecated) {
				t.Fatalf("iter %d: %s state %s but in-force=%v", iter, v.Version, s, inSet)
			}
		}
	}
}

func TestInForceSetGrowsWithLease(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	for iter := 0; iter < 300; iter++ {
		rs := randomRecords(r, 1+r.Intn(5))
		ts := at("2026-01-01T00:00:00Z").Add(timex.Duration(r.Intn(400)) * timex.Day)
		for _, v := range InForceSet(rs, ts, 0) {
			if !InForce(rs, v, ts, 10) {
				t.Fatalf("iter %d: %s in force without lease but not with it", iter, v.Version)
			}
		}
	}
}

func TestT_HUB_007_MergeKeepsDatesAndContinuityDetectsChanges(t *testing.T) {
	prev := &Accepted{Sequence: 418, Raw: []byte("a"), Known: map[string]Record{"1.0.0": f6()[0], "2.0.0": f6()[1]}}
	next := ListingSubject{Sequence: 419, Versions: f6()}
	next.Versions[1].EnforcedFrom = next.Versions[1].EnforcedFrom.Add(-timex.Day)
	if _, err := CheckContinuity(prev, next, []byte("b")); codeOf(err) != codes.SyncDatesChanged {
		t.Fatalf("got %v", err)
	}
}

func TestContinuityRollbackConflictAndDrop(t *testing.T) {
	revoked := f6()
	revoked[0].RevokedFrom = ptr(at("2026-11-12T00:00:00Z"))
	prev := &Accepted{Sequence: 418, Raw: []byte("a"), Known: map[string]Record{"1.0.0": revoked[0], "2.0.0": revoked[1]}}
	cases := []struct {
		next ListingSubject
		raw  string
		want codes.Code
	}{
		{ListingSubject{Sequence: 417, Versions: revoked}, "x", codes.SyncRollback},
		{ListingSubject{Sequence: 418, Versions: revoked}, "x", codes.SyncSequenceConflict},
		{ListingSubject{Sequence: 419, Versions: f6()[1:]}, "x", codes.SyncRevocationDropped},
		{ListingSubject{Sequence: 419, Versions: revoked}, "x", ""},
	}
	for _, c := range cases {
		if _, err := CheckContinuity(prev, c.next, []byte(c.raw)); codeOf(err) != c.want {
			t.Errorf("seq %d: got %v want %s", c.next.Sequence, err, c.want)
		}
	}
}

func TestCheckRecordsS7(t *testing.T) {
	p := func(semver.Version) Params { return Defaults() }
	if err := CheckRecords(f6(), p); err != nil {
		t.Fatal(err)
	}
	bad := f6()
	bad[1].NewContentFrom = bad[1].PublishedAt.Add(timex.Day)
	if err := CheckRecords(bad, p); codeOf(err) != codes.SyncDatesInvalid {
		t.Fatalf("got %v", err)
	}
	badInit := f6()
	badInit[0].NewContentFrom = badInit[0].PublishedAt.Add(2 * timex.Day)
	if err := CheckRecords(badInit, p); codeOf(err) != codes.SyncDatesInvalid {
		t.Fatalf("got %v", err)
	}
}

func TestParamsDefaultsValidate(t *testing.T) {
	if errs := Defaults().Validate(); len(errs) != 0 {
		t.Fatalf("defaults invalid: %v", errs)
	}
}

func TestClassOf(t *testing.T) {
	one := semver.MustParse("1.0.0")
	cases := map[string]Class{"1.0.1": Compatible, "1.1.0": Compatible, "2.0.0": Breaking}
	for v, want := range cases {
		if got, ok := ClassOf(semver.MustParse(v), &one); !ok || got != want {
			t.Errorf("%s: got %s", v, got)
		}
	}
	if _, ok := ClassOf(one, &one); ok {
		t.Fatal("non-increasing version accepted")
	}
}

// stateAt returns the reference state of version v of the F6 records at t.
func stateAt(v, t string) State {
	rs := f6()
	r, _ := Find(rs, semver.MustParse(v))
	return StateAt(rs, r, at(t))
}

func TestStateRow1_Revoked(t *testing.T) {
	rs := f6()
	rs[0].RevokedFrom = ptr(at("2026-11-12T00:00:00Z"))
	if s := StateAt(rs, rs[0], at("2026-11-12T00:00:00Z")); s != Revoked {
		t.Fatalf("got %s", s)
	}
	if s := StateAt(rs, rs[0], at("2026-11-11T23:59:59Z")); s == Revoked {
		t.Fatal("revoked one second early")
	}
}

func TestStateRow2_Scheduled(t *testing.T) {
	if s := stateAt("2.0.0", "2026-10-03T09:59:59Z"); s != Scheduled {
		t.Fatalf("got %s", s)
	}
}

func TestStateRow3_PublishedAtNewContent(t *testing.T) {
	if s := stateAt("2.0.0", "2026-10-03T10:00:00Z"); s != Published {
		t.Fatalf("got %s", s)
	}
}

func TestStateRow4_DeprecatedDuringCoexistence(t *testing.T) {
	if s := stateAt("1.0.0", "2026-10-03T10:00:00Z"); s != Deprecated {
		t.Fatalf("got %s", s)
	}
	if s := stateAt("1.0.0", "2026-11-02T09:59:59Z"); s != Deprecated {
		t.Fatalf("got %s one second before enforced_from", s)
	}
}

func TestStateRow5_Superseded(t *testing.T) {
	rs := []Record{f6()[0], {Version: semver.MustParse("1.1.0"), Class: Compatible, PublishedAt: at("2026-10-01T10:00:00Z"), NewContentFrom: at("2026-10-03T10:00:00Z"), EnforcedFrom: at("2026-10-03T10:00:00Z")}}
	if s := StateAt(rs, rs[0], at("2026-10-03T10:00:00Z")); s != Superseded {
		t.Fatalf("got %s", s)
	}
}

func TestStateRow6_RetiredAtEnforcedFrom(t *testing.T) {
	if s := stateAt("1.0.0", "2026-11-02T10:00:00Z"); s != Retired {
		t.Fatalf("got %s", s)
	}
}

func TestLeaseBarriersPlusMinusOneSecond(t *testing.T) {
	l := Defaults().LeaseMargin
	cases := map[string][]string{
		"2026-10-03T09:59:49Z": {"1.0.0"},
		"2026-10-03T09:59:50Z": {"2.0.0", "1.0.0"},
		"2026-11-02T10:00:09Z": {"2.0.0", "1.0.0"},
		"2026-11-02T10:00:10Z": {"2.0.0"},
	}
	for ts, want := range cases {
		if got := versions(InForceSet(f6(), at(ts), l)); len(got) != len(want) || got[0] != want[0] {
			t.Errorf("%s: got %v want %v", ts, got, want)
		}
	}
}

func TestParamsOneCodePerInvariant(t *testing.T) {
	cases := map[codes.Code]func(*Params){
		codes.LifecycleStalenessLtTTL: func(p *Params) { p.Freshness.MaxStaleness = 12 * timex.Hour },
		codes.LifecycleMinGrace:       func(p *Params) { p.MinGraceWindow = timex.Day },
		codes.LifecycleGraceTooShort:  func(p *Params) { p.GraceWindow = 5 * timex.Day },
		codes.LifecycleSyncInterval:   func(p *Params) { p.SyncInterval = 13 * timex.Hour },
		codes.LifecycleClockSkew:      func(p *Params) { p.ClockSkew = 0 },
		codes.LifecycleLease:          func(p *Params) { p.ClockSkew, p.LeaseMargin = 10*timex.Second, 5*timex.Second },
		codes.LifecyclePropagation:    func(p *Params) { p.PropagationWindow = 24 * timex.Hour; p.MinGraceWindow = timex.Day },
		codes.LifecycleMaxVersions:    func(p *Params) { p.MaxConcurrentVersions = 1 },
	}
	for want, mutate := range cases {
		p := Defaults()
		mutate(&p)
		errs := p.Validate()
		if len(errs) != 1 || errs[0].Code != want {
			t.Errorf("%s: got %v", want, errs)
		}
	}
}

func TestCheckRecordsBreakingBelowMinGrace(t *testing.T) {
	rs := f6()
	rs[1].EnforcedFrom = rs[1].NewContentFrom.Add(3 * timex.Day)
	if err := CheckRecords(rs, func(semver.Version) Params { return Defaults() }); codeOf(err) != codes.SyncDatesInvalid {
		t.Fatalf("got %v", err)
	}
}
