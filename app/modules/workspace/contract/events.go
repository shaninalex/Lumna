package contract

import (
	"net/mail"

	"gitlab.com/shaninalex/lumna/app/core/secure"
)

type InvitationCreated struct {
	Receiver           mail.Address
	Role               string
	InvitationLinkHash secure.Secret
	InitiatorId        int
}

func (e InvitationCreated) EventName() string {
	return "invitation/created"
}

type InvitationAccepted struct {
	InvitationId  int
	WorkspaceId   int
	RecipientsIds []int
}

func (e InvitationAccepted) EventName() string {
	return "invitation/accepted"
}
