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
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

type fakeObject struct {
	data  []byte
	attrs objectAttrs
	err   error
}

type fakeDLStore struct {
	objects map[string]fakeObject
}

func (f *fakeDLStore) openObject(_ context.Context, name string) (io.ReadCloser, objectAttrs, error) {
	obj, ok := f.objects[name]
	if !ok {
		return nil, objectAttrs{}, errObjectNotFound
	}
	if obj.err != nil {
		return nil, objectAttrs{}, obj.err
	}
	attrs := obj.attrs
	if attrs.Size == 0 && len(obj.data) > 0 {
		attrs.Size = int64(len(obj.data))
	}
	return io.NopCloser(bytes.NewReader(obj.data)), attrs, nil
}

func TestDLHandler(t *testing.T) {
	store := &fakeDLStore{
		objects: map[string]fakeObject{
			"camera/pkg/v1.4.2/pkg.json": {
				data: []byte(`{"version":"v1.4.2"}`),
				attrs: objectAttrs{
					ContentType: "application/json",
				},
			},
			"camera/pkg/@latest": {
				data: []byte("v1.4.2\n"),
			},
			"share/rv/v1.9.1/rv.gz": {
				data: []byte("gzip-bytes"),
				attrs: objectAttrs{
					ContentType: "application/gzip",
				},
			},
			"share/rv/@latest": {
				data: []byte("v1.9.1"),
			},
			"bad/empty/@latest": {
				data: []byte("   \n"),
			},
			"bad/traversal/@latest": {
				data: []byte("../secret"),
			},
			"bad/slash/@latest": {
				data: []byte("a/b"),
			},
			"bad/loop/@latest": {
				data: []byte("@latest"),
			},
			"broken/file.bin": {
				err: errors.New("backend unavailable"),
			},
		},
	}

	handler := newDLHandler(store)

	t.Run("direct file download", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dl/camera/pkg/v1.4.2/pkg.json", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, `{"version":"v1.4.2"}`, rec.Body.String())
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		assert.Equal(t, "20", rec.Header().Get("Content-Length"))
	})

	t.Run("HEAD request", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodHead, "/dl/camera/pkg/v1.4.2/pkg.json", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Body.Bytes())
		assert.Equal(t, "20", rec.Header().Get("Content-Length"))
	})

	t.Run("latest resolution", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dl/share/rv/@latest/rv.gz", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "gzip-bytes", rec.Body.String())
	})

	notFoundPaths := []string{
		"/dl/",
		"/dl/camera/",
		"/dl/camera/pkg/@latest",
		"/dl/camera/pkg/@latest/",
		"/dl/camera/pkg/v9.9.9/pkg.json",
		"/dl/missing/@latest/file.txt",
		"/dl/bad/empty/@latest/file.txt",
		"/dl/bad/traversal/@latest/file.txt",
		"/dl/bad/slash/@latest/file.txt",
		"/dl/bad/loop/@latest/file.txt",
		"/dl/../../etc/passwd",
	}
	for _, p := range notFoundPaths {
		t.Run("not found "+p, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, p, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
	}

	t.Run("method not allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/dl/camera/pkg/v1.4.2/pkg.json", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	})

	t.Run("backend error returns 500", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dl/broken/file.bin", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
