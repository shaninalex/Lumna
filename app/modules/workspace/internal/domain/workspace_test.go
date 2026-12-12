package domain_test

import (
	"errors"
	"testing"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/email"
	"gitlab.com/shaninalex/lumna/app/modules/workspace/internal/domain"
)

func TestNewInvitation(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	if _, err := domain.NewInvitation(1, "user@example.com", "owner", "hash", 1, now, 24*time.Hour); !errors.Is(err, domain.ErrUnknownRole) {
		t.Fatalf("bad role err = %v, want %v", err, domain.ErrUnknownRole)
	}
	if _, err := domain.NewInvitation(1, "not-an-email", domain.RoleMember, "hash", 1, now, 24*time.Hour); !errors.Is(err, email.ErrEmailParse) {
		t.Fatalf("bad email err = %v, want %v", err, email.ErrEmailParse)
	}

	inv, err := domain.NewInvitation(1, "  Alice@Example.COM ", domain.RoleAdmin, "hash123", 7, now, 24*time.Hour)
	if err != nil {
		t.Fatalf("NewInvitation unexpected err: %v", err)
	}
	if inv.Email != "alice@example.com" || inv.Role != domain.RoleAdmin || !inv.ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("unexpected invitation: %+v", inv)
	}
}

func TestProjectRename(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	p := domain.NewProject("Initial", 1, 1, now)

	if err := p.Rename("   ", now.Add(time.Minute)); !errors.Is(err, domain.ErrEmptyProjectTitle) {
		t.Fatalf("empty title err = %v, want %v", err, domain.ErrEmptyProjectTitle)
	}

	later := now.Add(time.Minute)
	if err := p.Rename("  Renamed  ", later); err != nil {
		t.Fatalf("Rename unexpected err: %v", err)
	}
	if p.Title != "Renamed" || !p.UpdatedAt.Equal(later) {
		t.Fatalf("unexpected project: %+v", p)
	}
}
