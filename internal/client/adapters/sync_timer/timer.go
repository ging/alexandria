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

// Package sync_timer is the driving adapter of the client timers: Sync when due, GC every gc_interval and the state watcher.
// It ticks on wall time but decides with the client Clock, so file_clock jumps take effect (REQ-CLI-003, REQ-CLI-008, REQ-CLI-033).
package sync_timer

import (
	"context"
	"time"

	"github.com/ging/alexandria/internal/client/app"
)

// Run syncs immediately and then checks every tick until ctx ends.
func Run(ctx context.Context, s *app.Sync, gc *app.GC, st *app.Status, tick time.Duration) {
	step := func() {
		s.RunIfDue()
		gc.RunIfDue()
		st.Watch()
	}
	step()
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			step()
		}
	}
}
