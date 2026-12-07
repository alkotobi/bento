package project

import (
	"context"

	"bento/core/apperr"
)

// SecretStore resolves named secrets such as database DSN references.
// The default implementation reports unavailable; a platform keyring adapter
// can be injected behind this interface.
type SecretStore interface {
	// Resolve returns the secret value for ref.
	Resolve(ctx context.Context, ref string) (string, error)
}

// UnavailableSecretStore reports credential_unavailable for any ref.
type UnavailableSecretStore struct{}

// Resolve returns ErrCredentialUnavailable.
func (UnavailableSecretStore) Resolve(_ context.Context, ref string) (string, error) {
	return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, nil)
}
