package infra

import (
	"context"
	"errors"

	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
)

// Authenticator implements contract.Authenticator
type Authenticator struct {
	identities  domain.IdentityRepo
	credentials domain.CredentialRepo
	hasher      domain.Hasher
}

func NewAuthenticator(
	i domain.IdentityRepo,
	c domain.CredentialRepo,
	h domain.Hasher,
) *Authenticator {
	return &Authenticator{identities: i, credentials: c, hasher: h}
}

// VerifyPassword returns the identity id on success.
func (a *Authenticator) VerifyPassword(ctx context.Context, email string, password secure.Secret) (int, error) {
	ident, err := a.identities.ByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return 0, contract.ErrInvalidCredentials // Do not expose user existence!
		}
		return 0, err
	}

	cred, err := a.credentials.ByIdentityAndProvider(ctx, ident.ID, domain.EmailCredentialProvider)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return 0, contract.ErrInvalidCredentials
		}
		return 0, err
	}

	if cred.PasswordHash == "" {
		return 0, contract.ErrInvalidCredentials
	}

	if err := a.hasher.Verify(cred.PasswordHash, password.Reveal()); err != nil {
		return 0, contract.ErrInvalidCredentials
	}

	if !ident.Active {
		return 0, contract.ErrInvalidCredentials
	}

	return ident.ID, nil
}

func (a *Authenticator) VerifyPasswordByID(ctx context.Context, identityID int, password secure.Secret) error {
	ident, err := a.identities.ByID(ctx, identityID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return contract.ErrInvalidCredentials
		}
		return err
	}

	cred, err := a.credentials.ByIdentityAndProvider(ctx, ident.ID, domain.EmailCredentialProvider)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return contract.ErrInvalidCredentials
		}
		return err
	}

	if cred.PasswordHash == "" {
		return contract.ErrInvalidCredentials
	}

	if err := a.hasher.Verify(cred.PasswordHash, password.Reveal()); err != nil {
		return contract.ErrInvalidCredentials
	}

	if !ident.Active {
		return contract.ErrInvalidCredentials
	}

	return nil
}
