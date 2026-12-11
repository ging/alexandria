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

// Package app implements the Publication use case behind /pub: head redirect, profile routes, versioned artefacts, manifests, blobs and vocabularies.
// It is built without the upstream fetcher, so an anonymous request never causes outbound traffic (REQ-SYS-005, REQ-HUB-011, REQ-HUB-016, REQ-HUB-027).
package app

import (
	"strconv"
	"strings"

	"github.com/ging/alexandria/internal/core/codes"
	"github.com/ging/alexandria/internal/core/lifecycle"
	"github.com/ging/alexandria/internal/core/ni"
	"github.com/ging/alexandria/internal/core/pkgv"
	"github.com/ging/alexandria/internal/core/semver"
	"github.com/ging/alexandria/internal/server/domain"
)

// Publication serves the public /pub content.
type Publication struct {
	d      Deps
	reader *VocabReader
}

// Artifact is a file served with its media type.
type Artifact struct {
	Bytes     []byte
	MediaType string
}

// Head returns the 303 target of /pub/{ns}: the odrl slot context of the head, another context, or its manifest (REQ-HUB-016).
func (p *Publication) Head(ns string) (string, error) {
	recs, rels, err := p.d.records(ns)
	if err != nil {
		return "", err
	}
	vt := lifecycle.InForceSet(recs, p.d.Clock.Now(), 0)
	if len(vt) == 0 {
		return "", codes.New(codes.APINotFound, "namespace %s has no version in force", ns)
	}
	for _, r := range rels {
		if semver.Compare(r.Record.Version, vt[0].Version) != 0 {
			continue
		}
		var other string
		for _, e := range r.Entries {
			switch {
			case e.Role == pkgv.RoleContext && e.Slot == "odrl":
				return "/pub/" + ns + "/" + r.Record.Version.String() + "/" + e.Path, nil
			case e.Role == pkgv.RoleContext && other == "":
				other = "/pub/" + ns + "/" + r.Record.Version.String() + "/" + e.Path
			}
		}
		if other != "" {
			return other, nil
		}
		return "/pub/packages/" + r.Record.Manifest.Segment() + "/manifest.json", nil
	}
	return "", codes.New(codes.APINotFound, "head of %s not found", ns)
}

// ProfileHead returns the 303 target of an unversioned profile file: the same file in the highest version in force that contains the profile.
func (p *Publication) ProfileHead(ns, token, file string) (string, error) {
	recs, rels, err := p.d.records(ns)
	if err != nil {
		return "", err
	}
	prefix := "profiles/odrl/" + token + "/"
	for _, v := range lifecycle.InForceSet(recs, p.d.Clock.Now(), 0) {
		for _, r := range rels {
			if semver.Compare(r.Record.Version, v.Version) != 0 {
				continue
			}
			for _, e := range r.Entries {
				if strings.HasPrefix(e.Path, prefix) && strings.HasSuffix(e.Path, "/"+file) && strings.Count(e.Path[len(prefix):], "/") == 1 {
					return "/pub/" + ns + "/" + r.Record.Version.String() + "/" + e.Path, nil
				}
			}
		}
	}
	return "", codes.New(codes.APINotFound, "no version in force of %s holds profile %s file %s", ns, token, file)
}

// ProfileVersion returns the 303 target of a versioned profile file: the highest published version whose package holds that profile version.
func (p *Publication) ProfileVersion(ns, token, profileVersion, file string) (string, error) {
	_, rels, err := p.d.records(ns)
	if err != nil {
		return "", err
	}
	want := "profiles/odrl/" + token + "/" + profileVersion + "/" + file
	var best *domain.Release
	for i, r := range rels {
		for _, e := range r.Entries {
			if e.Path == want && (best == nil || semver.Less(best.Record.Version, r.Record.Version)) {
				best = &rels[i]
			}
		}
	}
	if best == nil {
		return "", codes.New(codes.APINotFound, "no release of %s holds %s", ns, want)
	}
	return "/pub/" + ns + "/" + best.Record.Version.String() + "/" + want, nil
}

// VersionFile returns an artefact of a version by its package path.
func (p *Publication) VersionFile(ns, version, path string) (Artifact, error) {
	v, err := semver.Parse(version)
	if err != nil {
		return Artifact{}, codes.New(codes.APINotFound, "version %s not found", version)
	}
	_, rels, err := p.d.records(ns)
	if err != nil {
		return Artifact{}, err
	}
	for _, r := range rels {
		if semver.Compare(r.Record.Version, v) != 0 {
			continue
		}
		for _, e := range r.Entries {
			if e.Path == path {
				b, err := p.d.Blobs.Get(e.Digest.Hex())
				return Artifact{Bytes: b, MediaType: e.MediaType}, notFound(err, path)
			}
		}
	}
	return Artifact{}, codes.New(codes.APINotFound, "%s/%s not found", version, path)
}

// Manifest returns the signed manifest.json of a package by its digest segment.
func (p *Publication) Manifest(segment string) ([]byte, error) {
	d, err := ni.FromSegment(segment)
	if err != nil {
		return nil, codes.New(codes.APINotFound, "package %s not found", segment)
	}
	r, err := p.d.Store.ByManifest(d)
	if err != nil {
		return nil, notFound(err, "package "+segment)
	}
	return r.Manifest, nil
}

// Blob returns a content-addressed file by its SHA-256 hex.
func (p *Publication) Blob(hex string) ([]byte, error) {
	b, err := p.d.Blobs.Get(hex)
	if err != nil || ni.HexSum(b) != hex {
		return nil, codes.New(codes.APINotFound, "blob %s not found", hex)
	}
	return b, nil
}

// VocabLatest returns the URL of the last revision of a vocabulary.
func (p *Publication) VocabLatest(ns, name string) (string, error) {
	voc, err := p.reader.Get(ns, name)
	if err != nil {
		return "", err
	}
	last, ok := voc.Latest()
	if !ok {
		return "", codes.New(codes.APINotFound, "vocabulary %s has no revision", name)
	}
	return "/pub/" + ns + "/vocab/" + name + "/r/" + strconv.Itoa(last.N), nil
}

// VocabRevision returns the bytes of a revision with its vocabulary.
func (p *Publication) VocabRevision(ns, name string, n int) (domain.Vocabulary, []byte, error) {
	return p.reader.Revision(ns, name, n)
}
