package project

import (
	"context"
	"testing"

	"github.com/zalando/go-keyring"

	"bento/core/apperr"
)

func TestKeyringSecretStoreResolve(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)
	if err := keyring.Set("bento", "db-main", "dsn-value"); err != nil {
		t.Fatalf("set: %v", err)
	}
	store := KeyringSecretStore{Service: "bento"}
	got, err := store.Resolve(context.Background(), "db-main")
	if err != nil || got != "dsn-value" {
		t.Fatalf("resolve: %v %q", err, got)
	}
}

func TestKeyringSecretStoreMissing(t *testing.T) {
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)
	store := KeyringSecretStore{Service: "bento"}
	_, err := store.Resolve(context.Background(), "missing")
	if !apperr.Is(err, apperr.ErrCredentialUnavailable) {
		t.Fatalf("err=%v", err)
	}
}
