//go:build gui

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

// Package webui embeds the production build of gui/ (written to dist/ by "pnpm build:embed") into binaries built with -tags gui.
// The dist directory is a build artefact and is not committed; "make build-gui" produces it before compiling.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// assets is the console build rooted at dist/.
var assets = sub(dist)

// sub roots the embedded tree at dist/.
func sub(d embed.FS) fs.FS {
	s, err := fs.Sub(d, "dist")
	if err != nil {
		panic(err)
	}
	return s
}
