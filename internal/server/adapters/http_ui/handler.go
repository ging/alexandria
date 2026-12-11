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

// Package http_ui is the driving adapter that serves the embedded console on the hub listener under /ui/.
// It holds no logic: it tells the page it runs beside /v1 and /pub and which issuer and audience to offer for sign-in; laboratory tooling (DP-14).
package http_ui

import (
	"net/http"

	"github.com/ging/alexandria/internal/webui"
)

// Handler mounts the hub workspace of the console.
type Handler struct {
	Issuer   string
	Audience string
	Compiler string
	HubDID   string
}

// Register mounts /ui/ on mux and reports whether the console is compiled into this binary.
func (h Handler) Register(mux *http.ServeMux) bool {
	return webui.Mount(mux, webui.Config{Workspace: "hub", Issuer: h.Issuer, Audience: h.Audience, Compiler: h.Compiler, HubDID: h.HubDID})
}
