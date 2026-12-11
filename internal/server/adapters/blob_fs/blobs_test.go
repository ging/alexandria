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

// Tests of the content-addressed blob store.
// Bytes are only accepted under their own SHA-256 and are written read-only (REQ-SYS-005).
package blob_fs

import (
	"os"
	"testing"

	"github.com/ging/alexandria/internal/core/ni"
)

func TestPutGetByHash(t *testing.T) {
	s, _ := New(t.TempDir())
	b := []byte("blob")
	if err := s.Put(ni.HexSum(b), b); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(ni.HexSum(b))
	if err != nil || string(got) != "blob" {
		t.Fatalf("got %q %v", got, err)
	}
	if fi, _ := os.Stat(s.path(ni.HexSum(b))); fi.Mode().Perm()&0o222 != 0 {
		t.Fatal("blob is writable")
	}
}

func TestPutRejectsWrongHash(t *testing.T) {
	s, _ := New(t.TempDir())
	if err := s.Put(ni.HexSum([]byte("a")), []byte("b")); err == nil {
		t.Fatal("wrong hash accepted")
	}
}
