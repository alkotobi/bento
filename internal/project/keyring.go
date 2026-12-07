package project

import (
	"context"
	"errors"
	"strings"

	"github.com/zalando/go-keyring"

	"bento/core/apperr"
)

const defaultKeyringService = "bento"

// KeyringSecretStore resolves secrets from the OS keyring.
type KeyringSecretStore struct {
	// Service is the keyring service name.
	Service string
}

// DefaultSecretStore returns the platform keyring-backed secret store.
func DefaultSecretStore() SecretStore {
	return KeyringSecretStore{Service: defaultKeyringService}
}

// Resolve returns the secret value for ref from the OS keyring.
func (k KeyringSecretStore) Resolve(_ context.Context, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", apperr.Wrap(apperr.ErrInvalidRequest, "empty secret ref", nil)
	}
	service := strings.TrimSpace(k.Service)
	if service == "" {
		service = defaultKeyringService
	}
	secret, err := keyring.Get(service, ref)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, err)
		}
		return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, err)
	}
	if secret == "" {
		return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, nil)
	}
	return secret, nil
}
