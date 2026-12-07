//go:build !darwin

package project

import (
	"context"
)

// DefaultSecretStore returns the fallback secret store for unsupported platforms.
func DefaultSecretStore() SecretStore { return UnavailableSecretStore{} }

// Resolve is not used on non-darwin builds; DefaultSecretStore returns unavailable.
func (UnavailableSecretStore) ResolvePlatform(context.Context, string) (string, error) {
	return "", nil
}
