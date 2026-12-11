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

// Package scheduler is a driving adapter that reissues stale listings and re-checks the signing key on the hub clock.
// Ticks on wall time but decides with the hub Clock, so file_clock jumps trigger issuance (REQ-HUB-008, REQ-HUB-015).
package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/ging/alexandria/internal/core/logx"
	"github.com/ging/alexandria/internal/core/timex"
	"github.com/ging/alexandria/internal/server/app"
)

// Run reissues stale listings every tick and re-resolves the hub DID every keyEvery of hub time, until ctx ends.
func Run(ctx context.Context, h *app.Hub, c timex.Clock, tick time.Duration, keyEvery timex.Duration, logger *slog.Logger) {
	log := logx.Component(logger, "scheduler")
	t := time.NewTicker(tick)
	defer t.Stop()
	lastKey := c.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := c.Now()
			if now.Sub(lastKey) >= keyEvery || now < lastKey {
				h.Keys.CheckSigningKey()
				lastKey = now
			}
			if err := h.Listing.Tick(now); err != nil {
				log.ErrorContext(ctx, "listing tick failed", logx.Err(err))
			}
		}
	}
}
