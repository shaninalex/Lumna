package infra_test

import (
	"context"
	"errors"
	"testing"

	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/infra"
)

type stubIdentityRepo struct {
	byEmail map[string]domain.Identity
	byID    map[int]domain.Identity
}

func (s *stubIdentityRepo) Save(context.Context, domain.Identity) (domain.Identity, error) {
	return domain.Identity{}, nil
}
func (s *stubIdentityRepo) ByID(_ context.Context, id int) (domain.Identity, error) {
	if ident, ok := s.byID[id]; ok {
		return ident, nil
	}
	return domain.Identity{}, domain.ErrNotFound
}
func (s *stubIdentityRepo) ByEmail(_ context.Context, email string) (domain.Identity, error) {
	if ident, ok := s.byEmail[email]; ok {
		return ident, nil
	}
	return domain.Identity{}, domain.ErrNotFound
}
func (s *stubIdentityRepo) DisplayNames(context.Context, []int) (map[int]string, error) {
	return nil, nil
}
func (s *stubIdentityRepo) List(context.Context, int, int, *domain.Identity) ([]domain.Identity, error) {
	return nil, nil
}
func (s *stubIdentityRepo) ListByIDs(context.Context, []int) ([]domain.Identity, error) {
	return nil, nil
}
func (s *stubIdentityRepo) Update(context.Context, domain.Identity) error { return nil }
func (s *stubIdentityRepo) Delete(context.Context, int) error             { return nil }

type stubCredentialRepo struct {
	creds map[int]domain.Credential
}

func (s *stubCredentialRepo) Save(context.Context, domain.Credential) (domain.Credential, error) {
	return domain.Credential{}, nil
}
func (s *stubCredentialRepo) ByIdentityAndProvider(_ context.Context, id int, _ domain.Provider) (domain.Credential, error) {
	if c, ok := s.creds[id]; ok {
		return c, nil
	}
	return domain.Credential{}, domain.ErrNotFound
}
func (s *stubCredentialRepo) Update(context.Context, domain.Credential) error { return nil }

func TestAuthenticatorInactiveAccountReturnsInvalidCredentials(t *testing.T) {
	hasher := infra.NewHasher()
	hash, err := hasher.Hash("correct-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}

	inactive := domain.Identity{ID: 1, Email: "inactive@example.com", Active: false}
	active := domain.Identity{ID: 2, Email: "active@example.com", Active: true}

	auth := infra.NewAuthenticator(
		&stubIdentityRepo{
			byEmail: map[string]domain.Identity{
				inactive.Email: inactive,
				active.Email:   active,
			},
			byID: map[int]domain.Identity{
				inactive.ID: inactive,
				active.ID:   active,
			},
		},
		&stubCredentialRepo{
			creds: map[int]domain.Credential{
				inactive.ID: {IdentityID: inactive.ID, PasswordHash: hash},
				active.ID:   {IdentityID: active.ID, PasswordHash: hash},
			},
		},
		hasher,
	)

	ctx := context.Background()

	// Inactive account with wrong password must return ErrInvalidCredentials (not ErrNotActive).
	if _, err := auth.VerifyPassword(ctx, inactive.Email, secure.Secret("wrong-password")); !errors.Is(err, contract.ErrInvalidCredentials) {
		t.Fatalf("inactive + wrong password = %v, want ErrInvalidCredentials", err)
	}
	// Inactive account with right password must also return ErrInvalidCredentials.
	if _, err := auth.VerifyPassword(ctx, inactive.Email, secure.Secret("correct-password")); !errors.Is(err, contract.ErrInvalidCredentials) {
		t.Fatalf("inactive + right password = %v, want ErrInvalidCredentials", err)
	}

	// Same for VerifyPasswordByID.
	if err := auth.VerifyPasswordByID(ctx, inactive.ID, secure.Secret("wrong-password")); !errors.Is(err, contract.ErrInvalidCredentials) {
		t.Fatalf("VerifyPasswordByID inactive + wrong password = %v, want ErrInvalidCredentials", err)
	}
	if err := auth.VerifyPasswordByID(ctx, inactive.ID, secure.Secret("correct-password")); !errors.Is(err, contract.ErrInvalidCredentials) {
		t.Fatalf("VerifyPasswordByID inactive + right password = %v, want ErrInvalidCredentials", err)
	}

	// Active account with right password succeeds.
	id, err := auth.VerifyPassword(ctx, active.Email, secure.Secret("correct-password"))
	if err != nil || id != active.ID {
		t.Fatalf("active + right password = (%d, %v), want (%d, nil)", id, err, active.ID)
	}
	if err := auth.VerifyPasswordByID(ctx, active.ID, secure.Secret("correct-password")); err != nil {
		t.Fatalf("VerifyPasswordByID active + right password = %v, want nil", err)
	}
}
