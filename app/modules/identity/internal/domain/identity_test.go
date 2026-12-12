package domain_test

import (
	"errors"
	"testing"
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
)

func TestIdentityUpdateProfile(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	id := domain.NewIdentity("old@example.com", "Old Name", now)

	later := now.Add(time.Minute)
	if err := id.UpdateProfile("not-an-email", "New Name", later); !errors.Is(err, domain.ErrInvalidEmail) {
		t.Fatalf("bad email err = %v, want %v", err, domain.ErrInvalidEmail)
	}
	if err := id.UpdateProfile("new@example.com", "   ", later); !errors.Is(err, domain.ErrEmptyName) {
		t.Fatalf("empty name err = %v, want %v", err, domain.ErrEmptyName)
	}
	if err := id.UpdateProfile("  New@Example.COM ", "  New Name ", later); err != nil {
		t.Fatalf("UpdateProfile unexpected err: %v", err)
	}
	if id.Email != "new@example.com" || id.FullName != "New Name" || !id.Updated.Equal(later) {
		t.Fatalf("unexpected identity: %+v", id)
	}
}
