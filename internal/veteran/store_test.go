package veteran

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryStoreCreateAndGet(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	now := time.Now().UTC()

	p := Profile{
		ID:             "vet-1",
		UserID:         "user-1",
		ServiceBranch:  BranchArmy,
		TradeCode:      "SIG-101",
		YearsOfService: 12,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := store.Create(ctx, p); err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	got, err := store.GetByID(ctx, "vet-1")
	if err != nil {
		t.Fatalf("unexpected get error: %v", err)
	}

	if got.ID != p.ID || got.TradeCode != p.TradeCode {
		t.Fatalf("mismatch got=%+v want=%+v", got, p)
	}

	if got.Consent.AIProcessingAllowed {
		t.Fatalf("expected default AIProcessingAllowed to be false")
	}

	if err := store.Create(ctx, p); !errors.Is(err, ErrAlreadyExist) {
		t.Fatalf("expected ErrAlreadyExist, got %v", err)
	}

}

func TestMemoryStoreNotFoundAndInvalid(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()

	if _, err := store.GetByID(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	invalid := Profile{
		ID:             "vet-bad",
		UserID:         "user-bad",
		ServiceBranch:  "INVALID",
		TradeCode:      "SIG-101",
		YearsOfService: 0,
	}

	if err := store.Create(ctx, invalid); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}
