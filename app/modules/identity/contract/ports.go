package contract

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/secure"
)

type Authenticator interface {
	VerifyPassword(ctx context.Context, email string, password secure.Secret) (int, error)
	VerifyPasswordByID(ctx context.Context, identityID int, password secure.Secret) error
}

type Profiler interface {
	ByID(ctx context.Context, id int) (ProfileView, error)
	ByIDs(ctx context.Context, id []int) ([]ProfileView, error)
}

type Mailer interface {
	Send(ctx context.Context, to, template string, data map[string]any) error
}
