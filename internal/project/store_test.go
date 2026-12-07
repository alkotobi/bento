package project

import (
	"context"
	"testing"
	"time"

	"bento/core/apperr"
)

// fixed now is a deterministic clock for tests.
var fixed = FixedClock{T: time.Unix(1_700_000_000, 0)}

// TestCreateAssignsSequentialIDs verifies created projects get stable, increasing
// IDs and the injected timestamp.
func TestCreateAssignsSequentialIDs(t *testing.T) {
	s := NewMemoryStore(fixed)

	p1, err := s.Create(context.Background(), "Alpha")
	if err != nil {
		t.Fatalf("create 1: %v", err)
	}
	p2, err := s.Create(context.Background(), "Beta")
	if err != nil {
		t.Fatalf("create 2: %v", err)
	}
	if p1.ID != "p1" || p2.ID != "p2" {
		t.Fatalf("ids = %q, %q; want p1, p2", p1.ID, p2.ID)
	}
	if p1.CreatedAt != fixed.T || p2.CreatedAt != fixed.T {
		t.Fatalf("timestamps not from injected clock: %v %v", p1.CreatedAt, p2.CreatedAt)
	}
	if p1.Name != "Alpha" || p2.Name != "Beta" {
		t.Fatalf("names not stored: %q %q", p1.Name, p2.Name)
	}
}

// TestCreateRejectsEmpty verifies an empty project name is an invalid request.
func TestCreateRejectsEmpty(t *testing.T) {
	s := NewMemoryStore(fixed)
	if _, err := s.Create(context.Background(), "  "); !apperr.Is(err, apperr.ErrInvalidRequest) {
		t.Fatalf("want invalid request, got %v", err)
	}
}

// TestGetFoundAndMissing verifies Get returns a stored project and a not-found
// error for an unknown id.
func TestGetFoundAndMissing(t *testing.T) {
	s := NewMemoryStore(fixed)
	p, err := s.Create(context.Background(), "Alpha")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.Get(context.Background(), p.ID)
	if err != nil || got.ID != p.ID {
		t.Fatalf("Get = %v, %v", got, err)
	}
	if _, err := s.Get(context.Background(), "no-such"); !apperr.Is(err, apperr.ErrNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}

// TestListIsInsertionOrder verifies List preserves creation order.
func TestListIsInsertionOrder(t *testing.T) {
	s := NewMemoryStore(fixed)
	ctx := context.Background()
	_, _ = s.Create(ctx, "A")
	_, _ = s.Create(ctx, "B")
	list, err := s.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].Name != "A" || list[1].Name != "B" {
		t.Fatalf("unexpected list order: %v", list)
	}
}
