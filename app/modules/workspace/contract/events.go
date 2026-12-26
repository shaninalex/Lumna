package contract

import (
	"encoding/json"
	"net/mail"

	"gitlab.com/shaninalex/lumna/app/core/secure"
)

type InvitationCreated struct {
	Receiver           mail.Address  `json:"receiver"`
	Role               string        `json:"role"`
	InvitationLinkHash secure.Secret `json:"invitation_link_hash"`
	InitiatorId        int           `json:"initiator_id"`
}

func (e InvitationCreated) EventName() string {
	return "invitation/created"
}

type invitationCreatedJSON struct {
	Receiver           mail.Address `json:"receiver"`
	Role               string       `json:"role"`
	InvitationLinkHash string       `json:"invitation_link_hash"`
	InitiatorId        int          `json:"initiator_id"`
}

// MarshalJSON reveals InvitationLinkHash explicitly so outbox persistence preserves
// the one-time invitation token for the notifications subscriber.
func (e InvitationCreated) MarshalJSON() ([]byte, error) {
	return json.Marshal(invitationCreatedJSON{
		Receiver:           e.Receiver,
		Role:               e.Role,
		InvitationLinkHash: e.InvitationLinkHash.Reveal(),
		InitiatorId:        e.InitiatorId,
	})
}

func (e *InvitationCreated) UnmarshalJSON(data []byte) error {
	var raw invitationCreatedJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.Receiver = raw.Receiver
	e.Role = raw.Role
	e.InvitationLinkHash = secure.Secret(raw.InvitationLinkHash)
	e.InitiatorId = raw.InitiatorId
	return nil
}

type InvitationAccepted struct {
	InvitationId  int   `json:"invitation_id"`
	WorkspaceId   int   `json:"workspace_id"`
	RecipientsIds []int `json:"recipients_ids"`
}

func (e InvitationAccepted) EventName() string {
	return "invitation/accepted"
}
