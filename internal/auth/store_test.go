package auth

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryStoreCreateAndLookup(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	user := User{
		ID:        "user-1",
		Email:     "Veteran@Example.com",
		Role:      "veteran",
		CreatedAt: time.Now().UTC(),
	}

	if err := store.Create(ctx, user); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	byID, err := store.GetByID(ctx, "user-1")
	if err != nil {
		t.Fatalf("GetBYID failed: %v", err)
	}
	if byID.Email != "veteran@example.com" {
		t.Fatalf("expected normalized lowercase email, got %q", byID.Email)
	}

	byEmail, err := store.GetByEmail(ctx, "VETERAN@example.com")
	if err != nil {
		t.Fatalf("GetByEmail failed: %v", err)
	}

	if byEmail.ID != "user-1" {
		t.Fatalf("expected user-1, got %q", byEmail.ID)
	}
}

func TestMemoryStoreDuplicatesAndErrors(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()

	base := User{
		ID:        "user-1",
		Email:     "vet@example.com",
		Role:      "veteran",
		CreatedAt: time.Now().UTC(),
	}

	if err := store.Create(ctx, base); err != nil {
		t.Fatalf("setup create failed: %v", err)
	}

	//Duplicate ID
	dupID := base
	dupID.Email = "other@example.com"
	if err := store.Create(ctx, dupID); !errors.Is(err, ErrAlreadyExist) {
		t.Fatalf("expected ErrAlreadyExist for duplicate ID, got %v", err)
	}

	//Duplicate Email (different casing)
	dupEmail := base
	dupEmail.ID = "user-2"
	dupEmail.Email = "VET@EXAMPLE.COM"
	if err := store.Create(ctx, dupEmail); !errors.Is(err, ErrAlreadyExist) {
		t.Fatalf("expected ErrAlreadyExist  for duplicate email, got %v", err)
	}

	//Missing user
	if _, err := store.GetByID(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if _, err := store.GetByEmail(ctx, "missing@example.com"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	// Invalid input

	invalid := User{ID: "", Email: "bad-email", Role: ""}
	if err := store.Create(ctx, invalid); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}

}
