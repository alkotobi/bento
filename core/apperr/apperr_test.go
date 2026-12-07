package apperr

import (
	"errors"
	"testing"
)

// TestCodeKnown covers each mapped sentinel and the wrapping path.
func TestCodeKnown(t *testing.T) {
	cases := []struct {
		err  error
		code string
	}{
		{ErrInvalidRequest, "invalid_request"},
		{ErrNotFound, "not_found"},
		{ErrPermission, "permission_denied"},
		{ErrReadOnly, "read_only"},
		{ErrUnsavedChanges, "unsaved_changes"},
		{ErrUnsupportedFormat, "unsupported_format_version"},
		{ErrMigrationFailed, "migration_failed"},
		{ErrMediaNotFound, "media_not_found"},
		{ErrCredentialUnavailable, "credential_unavailable"},
		{Wrap(ErrNotFound, "no such table", nil), "not_found"},
		{Wrap(ErrReadOnly, "save read-only project", nil), "read_only"},
		{Wrap(ErrPermission, "connection closed", nil), "permission_denied"},
		{Wrap(ErrPermission, "connection closed", errors.New("socket err")), "permission_denied"},
	}
	for _, c := range cases {
		if got := Code(c.err); got != c.code {
			t.Errorf("Code(%v) = %q, want %q", c.err, got, c.code)
		}
	}
}

// TestCodeUnknown confirms an unmatched error falls back to "internal" and nil
// to "ok", rather than panicking or returning empty.
func TestCodeUnknown(t *testing.T) {
	if got := Code(errors.New("boom")); got != "internal" {
		t.Fatalf("Code(unknown) = %q, want internal", got)
	}
	if got := Code(nil); got != "ok" {
		t.Fatalf("Code(nil) = %q, want ok", got)
	}
}

// TestWrapNonNil guards against the fmt.Errorf nil-collapse when cause is nil.
func TestWrapNonNil(t *testing.T) {
	if err := Wrap(ErrInternal, "x", nil); err == nil {
		t.Fatal("Wrap returned nil cause")
	}
	if !Is(Wrap(ErrInternal, "x", nil), ErrInternal) {
		t.Fatal("Wrap lost the sentinel")
	}
}
