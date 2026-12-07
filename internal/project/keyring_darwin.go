//go:build darwin

package project

import (
	"context"
	"os/exec"
	"strings"

	"bento/core/apperr"
)

// KeychainSecretStore resolves secrets from the macOS login keychain.
type KeychainSecretStore struct {
	// Service is the Keychain service name.
	Service string
}

// DefaultSecretStore returns the platform secret store.
func DefaultSecretStore() SecretStore {
	return KeychainSecretStore{Service: "bento"}
}

// Resolve returns the secret value for ref from the macOS Keychain.
func (k KeychainSecretStore) Resolve(ctx context.Context, ref string) (string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", apperr.Wrap(apperr.ErrInvalidRequest, "empty secret ref", nil)
	}
	service := k.Service
	if service == "" {
		service = "bento"
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/security", "find-generic-password", "-a", ref, "-s", service, "-w")
	out, err := cmd.Output()
	if err != nil {
		return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, err)
	}
	secret := strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r")
	if secret == "" {
		return "", apperr.Wrap(apperr.ErrCredentialUnavailable, "credential unavailable: "+ref, nil)
	}
	return secret, nil
}
