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

// Package domain builds the VHub-Verdict header (RFC 9651 List of Tokens with parameters) and the DSP error bodies of §4.8.
// An absent providerPid or consumerPid is sent as null (Q4, REQ-CLI-013).
package domain

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/timex"
)

// HeaderName is the response header of §4.8.
const HeaderName = "VHub-Verdict"

// Item is one gate in enforce whose classification is not ok.
type Item struct {
	Result  Result
	Gate    Gate
	Code    codes.Code
	Rule    string
	Version string
	Sunset  *timex.Instant
}

// sfString serializes an RFC 9651 String.
func sfString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// Header serializes the list; version and sunset are only present on warnings.
func Header(items []Item) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		s := string(it.Result) + ";gate=" + string(it.Gate) + ";code=" + sfString(string(it.Code)) + ";rule=" + sfString(it.Rule)
		if it.Result == Warning && it.Version != "" {
			s += ";version=" + sfString(it.Version)
		}
		if it.Result == Warning && it.Sunset != nil {
			s += ";sunset=@" + strconv.FormatInt(int64(*it.Sunset), 10)
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}

// ErrorType returns the DSP error type of a message type.
func ErrorType(message string) string {
	switch {
	case message == "CatalogRequestMessage" || message == "DatasetRequestMessage":
		return "CatalogError"
	case strings.HasPrefix(message, "Contract"):
		return "ContractNegotiationError"
	case strings.HasPrefix(message, "Transfer"):
		return "TransferError"
	}
	return ""
}

// DSPError builds the reject body; pids are copied from the input message and null when absent.
func DSPError(message string, code codes.Code, reasons []string, providerPid, consumerPid *string) []byte {
	body := map[string]any{
		"@context": []string{"https://w3id.org/dspace/2025/1/context.jsonld"},
		"@type":    ErrorType(message),
		"code":     string(code),
		"reason":   reasons,
	}
	if body["@type"] != "CatalogError" {
		body["providerPid"], body["consumerPid"] = providerPid, consumerPid
	}
	b, _ := json.Marshal(body)
	return b
}
