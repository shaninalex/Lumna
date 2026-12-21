package domain

import "time"

type IdentityWorkspace struct {
	ID          int
	IdentityID  int
	WorkspaceID int
	CreatedAt   time.Time
	Role        string
}
