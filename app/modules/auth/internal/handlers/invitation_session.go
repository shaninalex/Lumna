package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type InvitationSession struct {
	tokens domain.TokenCodec[contract.InvitationClaims]
	clock  clock.Clock
}

func NewInvitationSession(t domain.TokenCodec[contract.InvitationClaims], clk clock.Clock) *InvitationSession {
	return &InvitationSession{tokens: t, clock: clk}
}

func (s *InvitationSession) Handle(_ context.Context, cmd contract.InvitationSession) (contract.InvitationSessionView, error) {
	token, ttl, err := s.tokens.Issue(contract.InvitationClaims{
		Email:        cmd.Email,
		InvitationID: cmd.InvitationID,
		Role:         cmd.Role,
		WorkspaceId:  cmd.WorkspaceId,
	}, s.clock.Now())
	if err != nil {
		return contract.InvitationSessionView{}, err
	}
	return contract.InvitationSessionView{
		Email:    cmd.Email,
		Role:     cmd.Role,
		Token:    token,
		Duration: ttl,
	}, nil
}
