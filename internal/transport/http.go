package transport

import (
	"encoding/json"
	"net/http"

	"bento/core/apperr"
	"bento/core/protocol"
)

const maxRequestBytes = 1 << 20

// NewHTTPHandler exposes a Dispatcher over a loopback HTTP JSON endpoint. POST
// /rpc accepts and returns protocol envelopes; GET /healthz reports readiness.
func NewHTTPHandler(d *Dispatcher) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"ready": true})
	})
	mux.HandleFunc("/rpc", func(w http.ResponseWriter, r *http.Request) {
		setCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
		var req protocol.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeHTTPResponse(w, http.StatusBadRequest, protocol.NewFail("", apperr.Code(apperr.ErrInvalidRequest), "malformed request"))
			return
		}
		if req.Version != protocol.ProtocolVersion {
			resp := protocol.NewFail(req.ID, apperr.Code(apperr.ErrInvalidRequest), "unsupported protocol version")
			writeHTTPResponse(w, http.StatusOK, resp)
			return
		}
		resp := d.Handle(r.Context(), req)
		writeHTTPResponse(w, http.StatusOK, resp)
	})
	return mux
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
}

func writeHTTPResponse(w http.ResponseWriter, status int, resp protocol.Response) {
	setResponseHeaders(w)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func setResponseHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}
