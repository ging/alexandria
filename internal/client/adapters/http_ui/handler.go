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

// Package http_ui is the driving adapter that serves the embedded console on the admin listener under /ui/.
// It is mounted only beside the admin API, never on DSP or management listeners (REQ-CLI-019); laboratory tooling (DP-14).
package http_ui

import (
	"net/http"

	"github.com/ging/alexandria/internal/webui"
)

// Handler mounts the client workspace of the console.
type Handler struct{}

// Register mounts /ui/ on mux and reports whether the console is compiled into this binary.
func (Handler) Register(mux *http.ServeMux) bool {
	return webui.Mount(mux, webui.Config{Workspace: "client"})
}
