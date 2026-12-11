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

// Unit tests for PostgreSQL DSN detection and constructor validation in the client store adapter.
// Live database contract tests live in store_integration_test.go behind the integration build tag (DP-2).
package store_postgres_test

import (
	"testing"

	"github.com/ging/alexandria/internal/client/adapters/store_postgres"
)

// dsnCases lists valid and invalid PostgreSQL connection string inputs.
var dsnCases = map[string]bool{
	"postgres://alexandria:secret@localhost:5432/alexandria_client":   true,
	"postgresql://alexandria:secret@localhost:5432/alexandria_client": true,
	"file:client.db":  false,
	"state/client.db": false,
	"":                false,
}

// TestIsDSN checks recognition of postgres:// and postgresql:// prefixes.
func TestIsDSN(t *testing.T) {
	for in, want := range dsnCases {
		if got := store_postgres.IsDSN(in); got != want {
			t.Errorf("IsDSN(%q) = %v, want %v", in, got, want)
		}
	}
}

// TestOpenRejectsNonPostgresTarget verifies Open rejects local file paths before dialing.
func TestOpenRejectsNonPostgresTarget(t *testing.T) {
	if _, err := store_postgres.Open("state/client.db"); err == nil {
		t.Fatal("expected non-postgres DSN to be rejected")
	}
}
