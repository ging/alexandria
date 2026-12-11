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

// Unit tests for DID documents and did:web URL derivation.
// Covers assertionMethod lookup and the insecure localhost option (DP-4, DP-5).
package did

import (
	"crypto/ed25519"
	"testing"
)

// key generates a deterministic Ed25519 public key for a kid.
func key(kid string) PublicKey {
	pub := ed25519.NewKeyFromSeed(make([]byte, 32)).Public().(ed25519.PublicKey)
	return PublicKey{Kid: kid, Key: pub}
}

func TestAssertionKeyFound(t *testing.T) {
	doc := NewDocument("did:web:hub.example.com", []PublicKey{key("did:web:hub.example.com#key-1")})
	if _, ok := doc.AssertionKey("did:web:hub.example.com#key-1"); !ok {
		t.Fatal("key not found")
	}
}

func TestAssertionKeyRequiresAssertionMethod(t *testing.T) {
	doc := NewDocument("did:web:hub.example.com", []PublicKey{key("did:web:hub.example.com#key-1")})
	doc.AssertionMethod = nil
	if _, ok := doc.AssertionKey("did:web:hub.example.com#key-1"); ok {
		t.Fatal("key outside assertionMethod accepted")
	}
}

func TestWebURL(t *testing.T) {
	cases := []struct {
		did      DID
		insecure bool
		want     string
	}{
		{"did:web:hub.example.com", false, "https://hub.example.com/.well-known/did.json"},
		{"did:web:hub.example.com:spaces:demo", false, "https://hub.example.com/spaces/demo/did.json"},
		{"did:web:localhost%3A8080", false, "https://localhost:8080/.well-known/did.json"},
		{"did:web:localhost%3A8080", true, "http://localhost:8080/.well-known/did.json"},
		{"did:web:hub.example.com", true, "https://hub.example.com/.well-known/did.json"},
	}
	for _, c := range cases {
		if got, err := WebURL(c.did, c.insecure); err != nil || got != c.want {
			t.Errorf("%s: got %s %v", c.did, got, err)
		}
	}
}

func TestResolveKeyIsLocal(t *testing.T) {
	d, vm := KeyDID(key("").Key)
	doc, err := ResolveKey(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := doc.AssertionKey(vm); !ok {
		t.Fatalf("did:key method %s not in assertionMethod", vm)
	}
}

func TestMultikeyRoundTrip(t *testing.T) {
	k := key("").Key
	got, err := DecodeMultikey(EncodeMultikey(k))
	if err != nil || !got.Equal(k) {
		t.Fatalf("round trip failed: %v", err)
	}
}

func TestParseMakesRelativeIdsAbsolute(t *testing.T) {
	doc, err := Parse([]byte(`{"id":"did:web:h","verificationMethod":[{"id":"#k","type":"Multikey","controller":"did:web:h","publicKeyMultibase":"` + EncodeMultikey(key("").Key) + `"}],"assertionMethod":["#k"]}`))
	if err != nil || !doc.HasKid("did:web:h#k") {
		t.Fatalf("relative id not resolved: %v", err)
	}
}
