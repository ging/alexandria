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

// Package app holds the two atomic cells of the client: the snapshot published by Sync and the rule set published by Rules.
// Each message loads both once, so it uses one package set and one rule revision (REQ-CLI-007, REQ-CLI-029).
package app

import (
	"sync/atomic"

	"github.com/ging/alexandria/internal/client/domain"
)

// Cell holds the current snapshot.
type Cell struct {
	p atomic.Pointer[domain.Snapshot]
}

// Load returns the current snapshot, or nil before the first E1.
func (c *Cell) Load() *domain.Snapshot { return c.p.Load() }

// Store publishes a snapshot.
func (c *Cell) Store(s *domain.Snapshot) { c.p.Store(s) }

// RulesCell holds the current rule set.
type RulesCell struct {
	p atomic.Pointer[domain.Ruleset]
}

// Load returns the current rule set, never nil once the client started.
func (c *RulesCell) Load() *domain.Ruleset {
	if rs := c.p.Load(); rs != nil {
		return rs
	}
	return &domain.Ruleset{Rules: []domain.Rule{}}
}

// Store publishes a rule set.
func (c *RulesCell) Store(rs *domain.Ruleset) { c.p.Store(rs) }
