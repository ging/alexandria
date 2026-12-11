//go:build integration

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

// Live PostgreSQL run of the deploytour DSL release: the same /v1 and /pub flow as release_e2e_test.go, with candidates and releases stored in PostgreSQL.
// Skips gracefully when PostgreSQL is unreachable; configure via ALEXANDRIA_TEST_POSTGRES_URL as the store adapter tests do (DP-2, REQ-HUB-001, REQ-HUB-004).
package compiler_dsl_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/ging/alexandria/internal/server/adapters/postgres"
)

// pgDefaultURL is the local Docker Compose PostgreSQL endpoint used when ALEXANDRIA_TEST_POSTGRES_URL is unset.
const pgDefaultURL = "postgres://alexandria:alexandria@127.0.0.1:5432/alexandria_hub?sslmode=disable"

// pgStore opens the server store inside a fresh PostgreSQL schema, dropped on cleanup, or skips when PostgreSQL is unreachable.
func pgStore(t *testing.T) *postgres.Store {
	t.Helper()
	base := os.Getenv("ALEXANDRIA_TEST_POSTGRES_URL")
	if base == "" {
		base = pgDefaultURL
	}
	admin, err := sql.Open("pgx", base)
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := admin.PingContext(ctx); err != nil {
		_ = admin.Close()
		t.Skipf("postgres not reachable (%v)", err)
	}
	raw := make([]byte, 6)
	_, _ = rand.Read(raw)
	schema := "test_dsl_" + hex.EncodeToString(raw)
	if _, err := admin.ExecContext(context.Background(), "CREATE SCHEMA "+schema); err != nil {
		_ = admin.Close()
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = admin.ExecContext(context.Background(), "DROP SCHEMA IF EXISTS "+schema+" CASCADE")
		_ = admin.Close()
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	s, err := postgres.Open(u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// TestPostgresDeploytourReleaseServesEveryArtefact verifies that a candidate frozen in PostgreSQL publishes and serves every artefact.
func TestPostgresDeploytourReleaseServesEveryArtefact(t *testing.T) {
	h := dtHubOn(t, dtCompiler(), pgStore(t))
	m := dtRelease(t, h)
	if got := pathsOf(m.Files); !slices.Equal(got, dtExpected) {
		t.Fatalf("manifest files\n got %v\nwant %v", got, dtExpected)
	}
	for _, f := range m.Files {
		st, _, b := h.Do(t, "GET", "/pub/"+dtNS+"/1.0.0/"+f.Path, "", nil, nil)
		sum := sha256.Sum256(b)
		if st != 200 || hex.EncodeToString(sum[:]) != f.Digest.Hex() {
			t.Errorf("%s: status %d, digest match %v", f.Path, st, hex.EncodeToString(sum[:]) == f.Digest.Hex())
		}
	}
}

// TestPostgresDeploytourHeadRedirectsIntoRelease verifies the head of the namespace after a PostgreSQL-backed release.
func TestPostgresDeploytourHeadRedirectsIntoRelease(t *testing.T) {
	h := dtHubOn(t, dtCompiler(), pgStore(t))
	dtRelease(t, h)
	if st, hdr, _ := h.Do(t, "GET", "/pub/"+dtNS, "", nil, nil); st != 303 || hdr.Get("Location") == "" {
		t.Fatalf("head: %d %q", st, hdr.Get("Location"))
	}
}
