package logx

import (
	"bytes"
	"testing"

	"log/slog"
)

// TestNopNoPanic verifies the Nop logger swallows any level without panicking.
func TestNopNoPanic(t *testing.T) {
	var l Logger = Nop{}
	l.Debug("d", "k", 1)
	l.Info("i", "k", 1)
	l.Error("e", "k", 1)
}

// TestSlogWrites verifies the Slog adapter forwards to a *slog.Logger at each
// level, keeping output structured and captured deterministically.
func TestSlogWrites(t *testing.T) {
	var buf bytes.Buffer
	sl := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	adapter := NewSlog(sl)
	adapter.Debug("debug-msg", "k", "v")
	adapter.Info("info-msg", "k", "v")
	adapter.Error("error-msg", "k", "v")

	out := buf.String()
	for _, want := range []string{"debug-msg", "info-msg", "error-msg", "k=v"} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Fatalf("log output missing %q; got: %s", want, out)
		}
	}
}
