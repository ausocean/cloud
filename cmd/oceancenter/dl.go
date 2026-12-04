/*
AUTHORS
  Elliot Shine <elliot@ausocean.org>

LICENSE
  Copyright (C) 2026 the Australian Ocean Lab (AusOcean)

  This file is part of Ocean Center. Ocean Center is free software: you can
  redistribute it and/or modify it under the terms of the GNU
  General Public License as published by the Free Software
  Foundation, either version 3 of the License, or (at your option)
  any later version.

  Ocean Center is distributed in the hope that it will be useful,
  but WITHOUT ANY WARRANTY; without even the implied warranty of
  MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
  GNU General Public License for more details.

  You should have received a copy of the GNU General Public License
  along with Ocean Center in gpl.txt.  If not, see
  <http://www.gnu.org/licenses/>.
*/

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"cloud.google.com/go/storage"
)

const (
	gcsScheme      = "gs://"
	latestSegment  = "@latest"
	maxLatestBytes = 1024
)

var (
	errObjectNotFound = errors.New("object not found")
	errInvalidPath    = errors.New("invalid path")
)

type objectAttrs struct {
	ContentType string
	Size        int64
}

type dlStore interface {
	openObject(ctx context.Context, name string) (io.ReadCloser, objectAttrs, error)
}

type gcsDLStore struct {
	bucket *storage.BucketHandle
	prefix string
}

func newGCSDLStore(ctx context.Context, bucketURL string) (*gcsDLStore, error) {
	bucket, prefix, err := parseGCSBucketURL(bucketURL)
	if err != nil {
		return nil, err
	}
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not create GCS client: %w", err)
	}
	return &gcsDLStore{
		bucket: client.Bucket(bucket),
		prefix: prefix,
	}, nil
}

func (s *gcsDLStore) openObject(ctx context.Context, name string) (io.ReadCloser, objectAttrs, error) {
	objName := name
	if s.prefix != "" {
		objName = path.Join(s.prefix, name)
	}
	r, err := s.bucket.Object(objName).ReadCompressed(true).NewReader(ctx)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return nil, objectAttrs{}, errObjectNotFound
		}
		return nil, objectAttrs{}, err
	}
	return r, objectAttrs{
		ContentType: r.Attrs.ContentType,
		Size:        r.Attrs.Size,
	}, nil
}

// parseGCSBucketURL parses a gs://bucket or gs://bucket/prefix URL.
func parseGCSBucketURL(raw string) (bucket, prefix string, err error) {
	if !strings.HasPrefix(raw, gcsScheme) {
		return "", "", fmt.Errorf("invalid GCS bucket URL %q: must start with %s", raw, gcsScheme)
	}
	rest := raw[len(gcsScheme):]
	if sep := strings.IndexByte(rest, '/'); sep != -1 {
		bucket = rest[:sep]
		prefix = strings.Trim(rest[sep+1:], "/")
	} else {
		bucket = rest
	}
	if bucket == "" {
		return "", "", fmt.Errorf("invalid GCS bucket URL %q: empty bucket name", raw)
	}
	return bucket, prefix, nil
}

// newDLHandler returns an http.Handler that serves /dl/ files from store,
// resolving @latest path segments using @latest text objects.
func newDLHandler(store dlStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		relPath := strings.TrimPrefix(r.URL.Path, "/dl/")
		if relPath == "" || relPath == r.URL.Path || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}

		resolved, err := resolveDLPath(r.Context(), store, relPath)
		if err != nil {
			if errors.Is(err, errObjectNotFound) || errors.Is(err, errInvalidPath) {
				http.NotFound(w, r)
				return
			}
			log.Printf("could not resolve /dl/%s: %v", relPath, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		rc, attrs, err := store.openObject(r.Context(), resolved)
		if err != nil {
			if errors.Is(err, errObjectNotFound) {
				http.NotFound(w, r)
				return
			}
			log.Printf("could not open /dl/%s (%s): %v", relPath, resolved, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		defer rc.Close()

		contentType := attrs.ContentType
		if contentType == "" {
			contentType = mime.TypeByExtension(path.Ext(resolved))
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		if attrs.Size >= 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(attrs.Size, 10))
		}

		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}

		if _, err := io.Copy(w, rc); err != nil {
			log.Printf("could not stream /dl/%s (%s): %v", relPath, resolved, err)
		}
	})
}

// resolveDLPath cleans relPath and resolves any @latest segments by reading
// the corresponding @latest text object from store.
func resolveDLPath(ctx context.Context, store dlStore, relPath string) (string, error) {
	cleaned := strings.TrimPrefix(path.Clean("/"+relPath), "/")
	if cleaned == "" || cleaned == "." {
		return "", errInvalidPath
	}

	parts := strings.Split(cleaned, "/")
	for i, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", errInvalidPath
		}
		if part != latestSegment {
			continue
		}
		// Reject requests targeting the @latest pointer object itself.
		if i == len(parts)-1 {
			return "", errInvalidPath
		}
		latestKey := path.Join(parts[:i+1]...)
		rc, _, err := store.openObject(ctx, latestKey)
		if err != nil {
			return "", err
		}
		b, readErr := io.ReadAll(io.LimitReader(rc, maxLatestBytes))
		rc.Close()
		if readErr != nil {
			return "", readErr
		}
		target := strings.TrimSpace(string(b))
		if target == "" || target == "." || target == ".." || target == latestSegment || strings.Contains(target, "/") {
			return "", fmt.Errorf("%w: invalid %s target %q", errInvalidPath, latestSegment, target)
		}
		parts[i] = target
	}

	return path.Join(parts...), nil
}
