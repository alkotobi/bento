package transport

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"bento/core/apperr"
)

// AssetFunc loads a stored media blob by id and returns its MIME type and bytes.
// It returns [apperr.ErrMediaNotFound] when no such asset exists and another typed
// error for other failures.
type AssetFunc func(ctx context.Context, id string) (mime string, data []byte, err error)

// NewAssetHandler serves stored media over GET/HEAD /assets/{id}. It sets the
// stored MIME type and an immutable cache header, and maps typed load errors to
// HTTP statuses (missing = 404, invalid = 400, other = 500).
func NewAssetHandler(load AssetFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/assets/")
		if id == "" || strings.Contains(id, "/") {
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			return
		}
		mime, data, err := load(r.Context(), id)
		if err != nil {
			writeAssetError(w, err)
			return
		}
		w.Header().Set("Content-Type", mime)
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		_, _ = w.Write(data)
	})
}

// writeAssetError maps a typed load error to an HTTP status without leaking
// internals to the client.
func writeAssetError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case apperr.Is(err, apperr.ErrMediaNotFound), apperr.Is(err, apperr.ErrNotFound):
		status = http.StatusNotFound
	case apperr.Is(err, apperr.ErrInvalidRequest):
		status = http.StatusBadRequest
	}
	http.Error(w, http.StatusText(status), status)
}
