package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bento/core/apperr"
	"bento/core/protocol"
)

func TestHTTPHandlerRoutesProtocolRequests(t *testing.T) {
	d := New()
	if err := d.Register("project.create", func(_ context.Context, req protocol.Request) (any, error) {
		return map[string]any{"name": req.Params}, nil
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv := httptest.NewServer(NewHTTPHandler(d))
	t.Cleanup(srv.Close)

	body, err := json.Marshal(protocol.NewRequest("http-1", "project.create", "Alpha"))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	resp, err := http.Post(srv.URL+"/rpc", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var envelope protocol.Response
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !envelope.OK || envelope.ID != "http-1" {
		t.Fatalf("response = %+v", envelope)
	}
}

func TestHTTPHandlerRejectsWrongMethodAndMalformedJSON(t *testing.T) {
	d := New()
	srv := httptest.NewServer(NewHTTPHandler(d))
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/rpc")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d", resp.StatusCode)
	}

	resp, err = http.Post(srv.URL+"/rpc", "application/json", bytes.NewBufferString("{"))
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed status = %d", resp.StatusCode)
	}
}

func TestHTTPHandlerMapsUnknownMethodToProtocolFailure(t *testing.T) {
	d := New()
	srv := httptest.NewServer(NewHTTPHandler(d))
	t.Cleanup(srv.Close)
	body := bytes.NewBufferString(`{"version":1,"id":"x","method":"missing"}`)
	resp, err := http.Post(srv.URL+"/rpc", "application/json", body)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	defer resp.Body.Close()
	var envelope protocol.Response
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if envelope.OK || envelope.Code != apperr.Code(apperr.ErrInvalidRequest) {
		t.Fatalf("response = %+v", envelope)
	}
}
