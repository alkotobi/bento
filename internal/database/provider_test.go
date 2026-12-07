package database

import (
	"context"
	"testing"

	"bento/core/apperr"
)

// openFakeConformance returns a seeded fake connection for the shared suite.
func openFakeConformance(t *testing.T, mode OperatingMode) Connection {
	c, err := NewFakeProvider().Open(context.Background(), Config{Mode: mode})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	c.(*fakeConn).SchemaTable(conformanceTable())
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func openTestConnection(t *testing.T, cfg Config) Connection {
	t.Helper()
	c, err := NewFakeProvider().Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	c.(*fakeConn).SchemaTable(conformanceTable())
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestFakeProviderConformance(t *testing.T) {
	runProviderConformance(t, openFakeConformance)
}

func TestRegistryRegisterGetAndRejectDuplicates(t *testing.T) {
	r := NewRegistry()
	p := NewFakeProvider()
	if err := r.Register(p); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got, err := r.Get("fake"); err != nil || got != p {
		t.Fatalf("Get = %v, %v", got, err)
	}
	if err := r.Register(p); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("duplicate error = %v, want invalid_request", err)
	}
	if _, err := r.Get("missing"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("missing error = %v, want not_found", err)
	}
}

func TestRegistryRejectsNilAndEmptyProvider(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(nil); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("nil error = %v, want invalid_request", err)
	}
	if err := r.Register(&emptyNameProvider{}); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("empty name error = %v, want invalid_request", err)
	}
}

func TestRegistryEnginesSortedWithCapabilities(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(NewSQLiteProvider()); err != nil {
		t.Fatalf("Register sqlite: %v", err)
	}
	if err := r.Register(NewFakeProvider()); err != nil {
		t.Fatalf("Register fake: %v", err)
	}
	engines := r.Engines()
	if len(engines) != 2 || engines[0].Name != "fake" || engines[1].Name != "sqlite" {
		t.Fatalf("engines = %#v, want [fake sqlite]", engines)
	}
	if !engines[0].Capabilities.Transactions || !engines[1].Capabilities.Transactions {
		t.Fatalf("capabilities = %#v", engines)
	}
}

type emptyNameProvider struct{}

func (*emptyNameProvider) Name() string               { return "" }
func (*emptyNameProvider) Capabilities() Capabilities { return Capabilities{} }
func (*emptyNameProvider) Open(context.Context, Config) (Connection, error) {
	return nil, nil
}
func (*emptyNameProvider) Close() error { return nil }
