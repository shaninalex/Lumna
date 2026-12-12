package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type Register struct {
	identityRepo domain.IdentityRepo
	credsRepo    domain.CredentialRepo
	hasher       domain.Hasher
	mailer       contract.Mailer
	tx           domain.TxRunner
	clock        clock.Clock
}

func NewRegister(
	i domain.IdentityRepo,
	c domain.CredentialRepo,
	h domain.Hasher,
	m contract.Mailer,
	tx domain.TxRunner,
	clk clock.Clock,
) *Register {
	return &Register{i, c, h, m, tx, clk}
}

// Handle - executes ExecRegister command
func (u *Register) Handle(ctx context.Context, cmd contract.Register) (contract.ProfileView, error) {
	var zero contract.ProfileView

	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return zero, err
	}

	if existing, err := u.identityRepo.ByEmail(ctx, cmd.Email); err == nil && existing.ID != 0 {
		return zero, domain.ErrEmailTaken
	}

	hash, err := u.hasher.Hash(cmd.Password.Reveal())
	if err != nil {
		return zero, err
	}

	writeUser := func(txCtx context.Context) (any, error) {
		if existing, err := u.identityRepo.ByEmail(txCtx, cmd.Email); err == nil && existing.ID != 0 {
			return zero, domain.ErrEmailTaken
		}

		identity, err := u.identityRepo.Save(txCtx, domain.NewIdentity(cmd.Email, cmd.FullName, u.clock.Now()))
		if err != nil {
			return zero, err
		}

		if _, err = u.credsRepo.Save(txCtx, domain.NewPasswordCredential(identity.ID, hash, identity.Email)); err != nil {
			return zero, err
		}

		return toProfileView(identity), nil
	}

	if u.tx != nil {
		out, err := u.tx.InTx(ctx, writeUser)
		if err != nil {
			return zero, err
		}
		return out.(contract.ProfileView), nil
	}

	out, err := writeUser(ctx)
	if err != nil {
		return zero, err
	}
	return out.(contract.ProfileView), nil
}
