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

// Package metrics provides a hand-written OpenMetrics exposition: classifications per gate, version and result, listing age and request latency.
// Avoids a metrics framework; only the three families of §4.11 are exposed (REQ-CLI-020, REQ-CLI-021).
package metrics

import (
	"fmt"
	"io"
	"sort"
	"sync"
)

// Registry accumulates metric values.
type Registry struct {
	mu           sync.Mutex
	counts       map[[4]string]int64
	latencySum   float64
	latencyCount int64
}

// New returns an empty registry.
func New() *Registry { return &Registry{counts: map[[4]string]int64{}} }

// Classified counts one gate classification.
func (r *Registry) Classified(rule, gate, version, result string) {
	r.mu.Lock()
	r.counts[[4]string{rule, gate, version, result}]++
	r.mu.Unlock()
}

// ObserveLatency records one request latency.
func (r *Registry) ObserveLatency(seconds float64) {
	r.mu.Lock()
	r.latencySum += seconds
	r.latencyCount++
	r.mu.Unlock()
}

// ContentType is the OpenMetrics text media type.
const ContentType = "application/openmetrics-text; version=1.0.0; charset=utf-8"

// Write renders the exposition with the given listing age in seconds (negative if none).
func (r *Registry) Write(w io.Writer, listingAge int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, _ = fmt.Fprintln(w, "# TYPE vhub_classifications counter")
	_, _ = fmt.Fprintln(w, "# HELP vhub_classifications Gate classifications by rule, gate, version and result.")
	keys := make([][4]string, 0, len(r.counts))
	for k := range r.counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return fmt.Sprint(keys[i]) < fmt.Sprint(keys[j]) })
	for _, k := range keys {
		_, _ = fmt.Fprintf(w, "vhub_classifications_total{rule=%q,gate=%q,version=%q,result=%q} %d\n", k[0], k[1], k[2], k[3], r.counts[k])
	}
	_, _ = fmt.Fprintln(w, "# TYPE vhub_listing_age_seconds gauge")
	if listingAge >= 0 {
		_, _ = fmt.Fprintf(w, "vhub_listing_age_seconds %d\n", listingAge)
	}
	_, _ = fmt.Fprintln(w, "# TYPE vhub_request_latency_seconds summary")
	_, _ = fmt.Fprintf(w, "vhub_request_latency_seconds_sum %g\n", r.latencySum)
	_, _ = fmt.Fprintf(w, "vhub_request_latency_seconds_count %d\n", r.latencyCount)
	_, _ = fmt.Fprintln(w, "# EOF")
}
