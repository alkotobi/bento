package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"bento/core/protocol"
)

// HTTPTransport sends protocol requests to a loopback or remote HTTP /rpc
// endpoint. The URL is supplied by the host; application handlers stay unchanged.
type HTTPTransport struct {
	url    string
	client *http.Client
}

// NewHTTPTransport builds an HTTP transport for rpcURL.
func NewHTTPTransport(rpcURL string) *HTTPTransport {
	return &HTTPTransport{
		url:    rpcURL,
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// Call posts one protocol envelope and decodes its matching response.
func (t *HTTPTransport) Call(ctx context.Context, req protocol.Request) (protocol.Response, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return protocol.Response{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(body))
	if err != nil {
		return protocol.Response{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpResp, err := t.client.Do(httpReq)
	if err != nil {
		return protocol.Response{}, err
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK {
		return protocol.Response{}, &HTTPStatusError{StatusCode: httpResp.StatusCode}
	}
	var resp protocol.Response
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return protocol.Response{}, err
	}
	return resp, nil
}

// Close releases the transport's reusable HTTP resources.
func (t *HTTPTransport) Close() error {
	t.client.CloseIdleConnections()
	return nil
}

// HTTPStatusError reports a non-200 response from an HTTP transport endpoint.
type HTTPStatusError struct {
	StatusCode int
}

// Error returns the HTTP status code with context.
func (e *HTTPStatusError) Error() string {
	return http.StatusText(e.StatusCode)
}
