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

// Package app implements the passive audit: a buffer of the last catalog responses re-classified against each newly verified version.
// It predicts warnings and rejections at new_content_from and enforced_from without contacting the connector (§4.11, Q5, REQ-CLI-023).
package app

import (
	"encoding/json"
	"sync"

	"github.com/ging/alexandria/internal/client/domain"
	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/timex"
)

// Audit is the passive audit buffer and report.
type Audit struct {
	Window    int
	Evaluator Evaluator
	Events    EventSink
	Clock     timex.Clock
	Namespace string
	mu        sync.Mutex
	responses [][]byte
	report    *AuditReport
}

// AuditEntry is one predicted outcome of a stored response.
type AuditEntry struct {
	Response       int           `json:"response"`
	At             timex.Instant `json:"at"`
	Classification string        `json:"classification"`
	Code           string        `json:"code"`
}

// AuditReport is GET /audit/reports/latest.
type AuditReport struct {
	GeneratedAt timex.Instant `json:"generated_at"`
	Version     string        `json:"version"`
	Entries     []AuditEntry  `json:"entries"`
}

// Observe stores a catalog response, keeping at most Window of them.
func (a *Audit) Observe(body []byte) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.responses = append(a.responses, append([]byte(nil), body...))
	if len(a.responses) > a.Window {
		a.responses = a.responses[len(a.responses)-a.Window:]
	}
}

// OnNewVersion classifies stored responses with catalog_entry at new_content_from(X) and enforced_from(X), in reference time.
func (a *Audit) OnNewVersion(x lifecycle.Record, snap *domain.Snapshot) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ref := *snap
	ref.Params.LeaseMargin = 0
	rep := &AuditReport{GeneratedAt: a.Clock.Now(), Version: x.Version.String(), Entries: []AuditEntry{}}
	for i, body := range a.responses {
		doc, ok := domain.Decode(body)
		sel, _ := json.Marshal(doc)
		for _, at := range []timex.Instant{x.NewContentFrom, x.EnforcedFrom} {
			c := domain.Classify(domain.ClassifyInput{Snap: &ref, State: domain.Active, TL: at, Unparseable: !ok}, func(v lifecycle.Record) domain.EvalResult {
				return a.Evaluator.Evaluate(domain.Message{Root: body, Selected: sel}, domain.GateCatalog, ref.Package(v))
			})
			var code codes.Code
			switch c.Result {
			case domain.Warning:
				code = codes.AuditWillWarn
			case domain.Violation:
				code = codes.AuditWillReject
			default:
				continue
			}
			rep.Entries = append(rep.Entries, AuditEntry{Response: i, At: at, Classification: string(c.Result), Code: string(code)})
			n := notice(EvAudit, a.Namespace, a.Clock.Now(), code, "response at "+at.String())
			n.Version = x.Version.String()
			a.Events.Emit(n)
		}
	}
	a.report = rep
}

// Latest returns the last audit report, if any.
func (a *Audit) Latest() *AuditReport {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.report
}
