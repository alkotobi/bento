// Package apperr defines the typed error sentinels for the application core and
// maps any wrapped one to a stable, transport-safe code string.
//
// Per AGENTS.md command 7, errors are never swallowed: services return them
// wrapped with context. Callers — notably the transport dispatcher — classify a
// failure via [Code] rather than by parsing the human message. A sentinel lives
// in this bottom layer so every package can classify errors downward only.
package apperr

import (
	"errors"
	"fmt"
)

// Sentinels every service error wraps. Use errors.Is (or [Code]) to classify.
var (
	// ErrInvalidRequest indicates malformed or out-of-range request params.
	ErrInvalidRequest = errors.New("bento: invalid request")
	// ErrNotFound indicates the named resource or record does not exist.
	ErrNotFound = errors.New("bento: not found")
	// ErrPermission indicates the caller may not perform the operation.
	ErrPermission = errors.New("bento: permission denied")
	// ErrReadOnly indicates the active project is open read-only.
	ErrReadOnly = errors.New("bento: read only")
	// ErrUnsavedChanges indicates an operation would replace a dirty project.
	ErrUnsavedChanges = errors.New("bento: unsaved changes")
	// ErrUnsupportedFormat indicates a bundle format version is unknown/newer.
	ErrUnsupportedFormat = errors.New("bento: unsupported format version")
	// ErrMigrationFailed indicates a bundle format migration step failed.
	ErrMigrationFailed = errors.New("bento: migration failed")
	// ErrMediaNotFound indicates a referenced media/asset blob is missing.
	ErrMediaNotFound = errors.New("bento: media not found")
	// ErrCredentialUnavailable indicates a referenced keyring secret is missing.
	ErrCredentialUnavailable = errors.New("bento: credential unavailable")
	// ErrInternal indicates an unexpected core failure.
	ErrInternal = errors.New("bento: internal error")
)

// codeMap is the sentinel-to-stable-code table the dispatcher reports to the
// frontend. Add new codes here, never by special-casing in a service.
var codeMap = map[error]string{
	ErrInvalidRequest:        "invalid_request",
	ErrNotFound:              "not_found",
	ErrPermission:            "permission_denied",
	ErrReadOnly:              "read_only",
	ErrUnsavedChanges:        "unsaved_changes",
	ErrUnsupportedFormat:     "unsupported_format_version",
	ErrMigrationFailed:       "migration_failed",
	ErrMediaNotFound:         "media_not_found",
	ErrCredentialUnavailable: "credential_unavailable",
	ErrInternal:              "internal",
}

// codeDefault is the fallback reported for a non-nil error matching no sentinel.
const codeDefault = "internal"

// Code returns the stable code for err, or codeDefault for an unmapped error and
// "ok" for nil. It walks the error chain via errors.Is so wrapped errors
// resolve to the root sentinel's code.
func Code(err error) string {
	if err == nil {
		return "ok"
	}
	for sentinel, code := range codeMap {
		if errors.Is(err, sentinel) {
			return code
		}
	}
	return codeDefault
}

// Is reports whether err wraps the given sentinel; a thin, named alias over
// errors.Is to keep call sites at the application boundary explicit.
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// Wrap returns a non-nil error that is classifiable as sentinel, carries msg as
// context, and chains cause (which may be nil). Use this instead of a bare
// fmt.Errorf at a service edge so downstream [Code] classification resolves.
func Wrap(sentinel error, msg string, cause error) error {
	base := errors.Join(sentinel, cause)
	return fmt.Errorf("%w: %s", base, msg)
}
