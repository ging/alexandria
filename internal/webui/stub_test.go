//go:build !gui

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

// Tests of the default build: without the gui tag no assets exist and nothing is mounted on a listener.
// This guards that plain "go build" binaries expose only their APIs.
package webui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultBuildHasNoConsole(t *testing.T) {
	if Enabled() {
		t.Fatal("console assets present without the gui tag")
	}
}

func TestMountIsNoOpWithoutAssets(t *testing.T) {
	mux := http.NewServeMux()
	if Mount(mux, Config{Workspace: "hub"}) {
		t.Fatal("Mount reported a mounted console")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ui/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
}
