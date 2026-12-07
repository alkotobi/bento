// Package logx provides the minimal structured-logging surface the core and
// services use. It keeps logging a small, injectable dependency so unit tests
// stay deterministic: pass [Nop] for silence, or [NewSlog] for structured
// output.
package logx

import "log/slog"

// Logger is the minimal structured-logging surface services depend on. Keys are
// passed as alternating key/value pairs.
type Logger interface {
	// Debug logs at slog.LevelDebug.
	Debug(msg string, kv ...any)
	// Info logs at slog.LevelInfo.
	Info(msg string, kv ...any)
	// Error logs at slog.LevelError.
	Error(msg string, kv ...any)
}

// Nop is a Logger that discards every message.
type Nop struct{}

// Debug discards.
func (Nop) Debug(string, ...any) {}

// Info discards.
func (Nop) Info(string, ...any) {}

// Error discards.
func (Nop) Error(string, ...any) {}

// Slog adapts a *slog.Logger to the [Logger] interface.
type Slog struct{ l *slog.Logger }

// NewSlog wraps a *slog.Logger.
func NewSlog(l *slog.Logger) *Slog {
	return &Slog{l: l}
}

// NewSlogStdout returns a [Logger] writing structured lines to stdout.
func NewSlogStdout() *Slog {
	return NewSlog(slog.New(slog.NewTextHandler(nil, &slog.HandlerOptions{Level: slog.LevelInfo})))
}

// Debug forwards at LevelDebug.
func (s *Slog) Debug(msg string, kv ...any) { s.l.Debug(msg, kv...) }

// Info forwards at LevelInfo.
func (s *Slog) Info(msg string, kv ...any) { s.l.Info(msg, kv...) }

// Error forwards at LevelError.
func (s *Slog) Error(msg string, kv ...any) { s.l.Error(msg, kv...) }
