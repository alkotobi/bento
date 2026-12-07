package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"bento/core/apperr"
)

func TestAssetHandlerServesBlob(t *testing.T) {
	handler := NewAssetHandler(func(_ context.Context, id string) (string, []byte, error) {
		if id != "m1" {
			return "", nil, apperr.Wrap(apperr.ErrMediaNotFound, "asset not found", nil)
		}
		return "image/png", []byte("png-bytes"), nil
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/m1", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != "png-bytes" {
		t.Fatalf("body = %q, want png-bytes", got)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got == "" {
		t.Fatalf("Cache-Control missing")
	}
}

func TestAssetHandlerHeadHasNoBody(t *testing.T) {
	handler := NewAssetHandler(func(context.Context, string) (string, []byte, error) {
		return "text/plain", []byte("hello"), nil
	})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/assets/m1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("HEAD body = %q, want empty", rec.Body.String())
	}
	if got := rec.Header().Get("Content-Length"); got != "5" {
		t.Fatalf("Content-Length = %q, want 5", got)
	}
}

func TestAssetHandlerMapsErrors(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"missing", apperr.Wrap(apperr.ErrMediaNotFound, "gone", nil), http.StatusNotFound},
		{"invalid", apperr.Wrap(apperr.ErrInvalidRequest, "bad", nil), http.StatusBadRequest},
		{"other", errors.New("boom"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewAssetHandler(func(context.Context, string) (string, []byte, error) {
				return "", nil, tc.err
			})
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/m1", nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestAssetHandlerRejectsBadRequests(t *testing.T) {
	called := false
	handler := NewAssetHandler(func(context.Context, string) (string, []byte, error) {
		called = true
		return "text/plain", []byte("x"), nil
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/assets/m1", nil))
	if rec.Code != http.StatusMethodNotAllowed || called {
		t.Fatalf("POST status = %d called = %v, want 405 without load", rec.Code, called)
	}

	for _, path := range []string{"/assets/", "/assets/a/b"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", path, rec.Code)
		}
	}
	if called {
		t.Fatalf("invalid paths should not call the loader")
	}
}
