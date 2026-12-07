// Package protocol defines the transport-independent, versioned request/response
// envelope shared by the Go core and the Vue frontend.
//
// It carries application commands and results without depending on any transport
// (NativeView IPC, HTTP, or a test-local transport), per docs/architecture.md §6
// and docs/bento_mobile_ready_architecture.md §6. The envelope must never depend
// on a host or transport: it is safe for "core" to import (downward-only deps).
//
// # Envelope Versioning
//
// Every message carries Version. Bump ProtocolVersion only when the wire shape
// changes incompatibly; add new optional fields without bumping where possible.
package protocol

// ProtocolVersion is the current message envelope version. Bump on incompatible
// changes and record the reasoning in an ADR.
const ProtocolVersion = 1

// Request is a validated, transport-independent command from the frontend to the
// Go core. Params is caller-supplied data that the Go side validates; it must
// never be trusted merely because it originated locally.
type Request struct {
	Version int         `json:"version"`
	ID      string      `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// Response is the transport-independent reply to a Request. On failure, Error is
// a typed, human-readable description and Result is nil. Code is the stable, 
// transport-safe classification (from core/apperr) carried alongside Error; it
// is omitempty so the wire shape is unchanged for responses without a code.
type Response struct {
	Version int         `json:"version"`
	ID      string      `json:"id"`
	OK      bool        `json:"ok"`
	Result  interface{} `json:"result,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    string      `json:"code,omitempty"`
}

// NewRequest builds a request pinned to the current protocol version.
func NewRequest(id, method string, params interface{}) Request {
	return Request{Version: ProtocolVersion, ID: id, Method: method, Params: params}
}

// NewOK builds a successful response echoing the request id.
func NewOK(rid string, result interface{}) Response {
	return Response{Version: ProtocolVersion, ID: rid, OK: true, Result: result}
}

// NewErr builds a failed response echoing the request id.
func NewErr(rid, msg string) Response {
	return Response{Version: ProtocolVersion, ID: rid, OK: false, Error: msg}
}

// NewFail builds a failed response carrying the stable classification code from
// core/apperr alongside the human message, echoing the request id.
func NewFail(rid, code, msg string) Response {
	return Response{Version: ProtocolVersion, ID: rid, OK: false, Error: msg, Code: code}
}
