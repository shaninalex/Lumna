package storage_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"gitlab.com/shaninalex/lumna"
	"gitlab.com/shaninalex/lumna/app/modules/workspace/internal/domain"
	"gitlab.com/shaninalex/lumna/app/modules/workspace/internal/infra/storage"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestIdentityWorkspaceRepo(t *testing.T) {
	ctx := context.Background()

	dbPath := filepath.Join(t.TempDir(), "identity_workspace.db")
	cfg := test.NewMockConfig(map[string]any{
		"env":          "testing",
		"database.url": dbPath + "?_foreign_keys=on",
	})
	db := database.New(&cfg)
	t.Cleanup(func() { _ = db.Close() })

	migrator, err := database.NewMigrator(db.From(ctx), lumna.StaticFS("resources/migrations"))
	if err != nil {
		t.Fatalf("new migrator: %v", err)
	}
	if err := migrator.Up(); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	raw := db.From(ctx)
	if err := raw.Exec(`INSERT INTO identities (id, email, full_name, active) VALUES (1, 'a@example.com', 'Alice', 1)`).Error; err != nil {
		t.Fatalf("seed identity: %v", err)
	}
	if err := raw.Exec(`INSERT INTO workspaces (id, title, owner_email) VALUES (1, 'ws1', 'a@example.com'), (2, 'ws2', 'a@example.com')`).Error; err != nil {
		t.Fatalf("seed workspaces: %v", err)
	}

	repo := storage.NewIdentityWorkspaceRepo(db)
	now := time.Now().UTC().Truncate(time.Second)

	m1, err := repo.Save(ctx, domain.IdentityWorkspace{
		IdentityID:  1,
		WorkspaceID: 1,
		CreatedAt:   now,
		Role:        domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("save m1: %v", err)
	}
	m2, err := repo.Save(ctx, domain.IdentityWorkspace{
		IdentityID:  1,
		WorkspaceID: 2,
		CreatedAt:   now,
		Role:        domain.RoleMember,
	})
	if err != nil {
		t.Fatalf("save m2: %v", err)
	}

	if m1.ID <= 0 || m2.ID <= 0 || m1.ID == m2.ID {
		t.Fatalf("expected distinct positive membership IDs, got m1=%d m2=%d", m1.ID, m2.ID)
	}

	ws1Members, err := repo.ByWorkspaceId(ctx, 1)
	if err != nil {
		t.Fatalf("list ws1: %v", err)
	}
	if len(ws1Members) != 1 || ws1Members[0].ID != m1.ID || ws1Members[0].IdentityID != 1 {
		t.Fatalf("unexpected ws1 members: %+v", ws1Members)
	}

	// Deleting m2 using workspace 1 must fail with ErrMemberNotFound.
	if err := repo.Delete(ctx, m2.ID, 1); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("expected ErrMemberNotFound for cross-workspace delete, got %v", err)
	}

	// Deleting m2 in workspace 2 succeeds without affecting workspace 1.
	if err := repo.Delete(ctx, m2.ID, 2); err != nil {
		t.Fatalf("delete m2: %v", err)
	}

	ws2Members, err := repo.ByWorkspaceId(ctx, 2)
	if err != nil {
		t.Fatalf("list ws2: %v", err)
	}
	if len(ws2Members) != 0 {
		t.Fatalf("expected empty ws2 members after delete, got %+v", ws2Members)
	}

	ws1MembersAfter, err := repo.ByWorkspaceId(ctx, 1)
	if err != nil {
		t.Fatalf("list ws1 after delete: %v", err)
	}
	if len(ws1MembersAfter) != 1 || ws1MembersAfter[0].ID != m1.ID {
		t.Fatalf("expected ws1 membership intact, got %+v", ws1MembersAfter)
	}
}
