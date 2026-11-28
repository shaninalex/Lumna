package domain

import (
	"net/mail"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/errs"
)

type EntryType string

const (
	InvitationEntryType = "invitation"
)

type EmailStatus string

var (
	EmailStatusPending EmailStatus = "pending"
	EmailStatusSending EmailStatus = "sending"
	EmailStatusSent    EmailStatus = "sent"
	EmailStatusError   EmailStatus = "error"
)

type Email struct {
	ID        int
	Subject   string
	Html      string
	Text      string
	Type      EntryType
	Status    EmailStatus
	Attempts  int16
	Receivers []mail.Address
	Message   string
	SendAt    time.Time
	CreatedAt time.Time
}

func (s *Email) Retry(msg string) {
	s.Message = msg
	s.Attempts += 1
}

func (s *Email) Failed(msg string) {
	s.Message = msg
	s.Status = "failed"
}

func (s *Email) Sent(t time.Time) {
	s.SendAt = t
	s.Status = "sent"
	s.Message = ""
}

var (
	EntryWasNotFoundError = errs.Define(errs.KindNotFound, "NOTIFICATIONS_EMAIL_NOT_FOUND", "email entry was not found")
)
