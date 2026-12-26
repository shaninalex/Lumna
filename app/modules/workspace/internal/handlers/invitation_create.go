package handlers

import (
	"context"
	"log/slog"
	"net/mail"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/workspace/contract"
	"gitlab.com/shaninalex/lumna/app/modules/workspace/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type CreateInvitation struct {
	repo   domain.InvitationRepo
	hasher domain.TokenHasher
	clk    clock.Clock
	bus    *bus.EventBus
	logger *slog.Logger
}

func NewCreateInvitation(repo domain.InvitationRepo, hasher domain.TokenHasher, clk clock.Clock, bus *bus.EventBus, logger *slog.Logger) *CreateInvitation {
	return &CreateInvitation{repo, hasher, clk, bus, logger}
}

func (s *CreateInvitation) Handle(ctx context.Context, cmd contract.CreateInvitation) (contract.InvitationView, error) {
	publicToken, hash, err := s.hasher.CreateToken()
	if err != nil {
		return contract.InvitationView{}, err
	}

	domainInvitation, err := domain.NewInvitation(
		cmd.Invitation.WorkspaceID,
		cmd.Invitation.Email,
		cmd.Invitation.Role,
		hash,
		cmd.Invitation.InvitedBy,
		s.clk.Now(),
		24*time.Hour,
	)
	if err != nil {
		return contract.InvitationView{}, err
	}

	invitations, err := s.repo.ListByWorkspaceId(ctx, domainInvitation.WorkspaceID)
	if err != nil {
		return contract.InvitationView{}, err
	}

	for _, inv := range invitations {
		if inv.Email == domainInvitation.Email {
			if inv.IsAccepted() {
				return contract.InvitationView{}, domain.InvitationAlreadyAcceptedError
			} else if inv.IsRevoked() {
				return contract.InvitationView{}, domain.InvitationAlreadyRevokedError
			}

			return contract.InvitationView{}, domain.InvitationAlreadyExistsError
		}
	}

	inv, err := s.repo.Create(ctx, domainInvitation)
	if err != nil {
		return contract.InvitationView{}, err
	}

	invitationEvent := contract.InvitationCreated{
		Receiver:           mail.Address{Address: domainInvitation.Email},
		Role:               domainInvitation.Role,
		InvitationLinkHash: secure.Secret(publicToken),
	}
	if a, ok := actor.From(ctx); ok {
		invitationEvent.InitiatorId = a.IdentityID
	}
	if err = s.bus.Publish(ctx, invitationEvent); err != nil {
		return contract.InvitationView{}, err
	}

	return toInvitationView(inv), nil
}
