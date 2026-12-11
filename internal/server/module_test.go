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

// Tests of the DID document the hub serves at /.well-known/did.json: active key plus retained rotated keys, only for did:web.
// Fixtures are in-memory Ed25519 keys behind a stub signer (REQ-HUB-032, REQ-HUB-033).
package server

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"github.com/ging/alexandria/internal/core/did"
	"github.com/ging/alexandria/internal/core/timex"
	"github.com/ging/alexandria/internal/server/config"
)

// hubWeb is the did:web identifier of the test hub.
const hubWeb = did.DID("did:web:hub.example.com")

// stubSigner exposes a fixed key and verification method without signing.
type stubSigner struct {
	vm  string
	key ed25519.PublicKey
}

// VerificationMethod returns the method of the stub key.
func (s stubSigner) VerificationMethod() string { return s.vm }

// PublicKey returns the stub key.
func (s stubSigner) PublicKey() ed25519.PublicKey { return s.key }

// Sign is not used by these tests.
func (s stubSigner) Sign([]byte, timex.Instant) ([]byte, error) { return nil, nil }

// newKey returns a fresh Ed25519 public key.
func newKey(t *testing.T) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub
}

func TestT_HUB_032_033_DIDDocumentListsActiveAndRetainedKeys(t *testing.T) {
	old := newKey(t)
	retained := []config.RetainedKey{{VerificationMethod: string(hubWeb) + "#key-1", PublicKeyMultibase: did.EncodeMultikey(old)}}
	b, err := publishedDIDDocument(hubWeb, stubSigner{vm: string(hubWeb) + "#key-2", key: newKey(t)}, retained)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := did.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.HasKid(string(hubWeb)+"#key-1") || !doc.HasKid(string(hubWeb)+"#key-2") {
		t.Fatalf("assertionMethod %v", doc.AssertionMethod)
	}
}

func TestT_HUB_032_DIDDocumentRejectsRetainedKeyOfAnotherDID(t *testing.T) {
	retained := []config.RetainedKey{{VerificationMethod: "did:web:other.example#k", PublicKeyMultibase: did.EncodeMultikey(newKey(t))}}
	if _, err := publishedDIDDocument(hubWeb, stubSigner{vm: string(hubWeb) + "#k", key: newKey(t)}, retained); err == nil {
		t.Fatal("a key of another DID was published")
	}
}

func TestT_HUB_032_DIDDocumentIsNotServedForDIDKey(t *testing.T) {
	k := newKey(t)
	d, vm := did.KeyDID(k)
	b, err := publishedDIDDocument(d, stubSigner{vm: vm, key: k}, nil)
	if err != nil || b != nil {
		t.Fatalf("did:key document %s, %v", b, err)
	}
}
