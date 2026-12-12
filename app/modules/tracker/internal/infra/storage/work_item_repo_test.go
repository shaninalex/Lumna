package storage_test

import (
	"context"
	"path/filepath"
	"testing"

	"gitlab.com/shaninalex/lumna"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/infra/storage"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gitlab.com/shaninalex/lumna/app/test"
)

func TestWorkingItemRepoListFiltersAndPagination(t *testing.T) {
	ctx := context.Background()

	dbPath := filepath.Join(t.TempDir(), "tracker_list.db")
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
	if err := raw.Exec(`INSERT INTO identities (id, email, full_name, active) VALUES (1, 'a@example.com', 'Alice', 1), (2, 'b@example.com', 'Bob', 1)`).Error; err != nil {
		t.Fatalf("seed identities: %v", err)
	}
	if err := raw.Exec(`INSERT INTO workspaces (id, title, owner_email) VALUES (1, 'ws', 'a@example.com')`).Error; err != nil {
		t.Fatalf("seed workspace: %v", err)
	}
	if err := raw.Exec(`INSERT INTO projects (id, workspace_id, title) VALUES (1, 1, 'proj')`).Error; err != nil {
		t.Fatalf("seed project: %v", err)
	}

	scopeRepo := storage.NewScopeRepo(db)
	stageRepo := storage.NewStageRepo(db)
	itemRepo := storage.NewWorkingItemRepo(db)

	scope, err := scopeRepo.Create(ctx, domain.Scope{ProjectID: 1, Name: "Board"})
	if err != nil {
		t.Fatalf("create scope: %v", err)
	}
	stageA, err := stageRepo.Create(ctx, domain.Stage{ScopeID: scope.ID, Name: "Todo", Category: contract.StageCategoryBacklog, Position: "a0"})
	if err != nil {
		t.Fatalf("create stageA: %v", err)
	}
	stageB, err := stageRepo.Create(ctx, domain.Stage{ScopeID: scope.ID, Name: "Doing", Category: contract.StageCategoryInProgress, Position: "a1"})
	if err != nil {
		t.Fatalf("create stageB: %v", err)
	}

	wi1, err := itemRepo.Create(ctx, domain.WorkItem{ProjectID: 1, ScopeID: scope.ID, StageID: stageA.ID, Type: domain.WorkItemTypeTask, Title: "Fix Auth Login", Description: "handle 401", Rank: "a0"})
	if err != nil {
		t.Fatalf("create wi1: %v", err)
	}
	wi2, err := itemRepo.Create(ctx, domain.WorkItem{ProjectID: 1, ScopeID: scope.ID, StageID: stageA.ID, Type: domain.WorkItemTypeTask, Title: "Add Kanban", Description: "drag and drop", Rank: "a1"})
	if err != nil {
		t.Fatalf("create wi2: %v", err)
	}
	wi3, err := itemRepo.Create(ctx, domain.WorkItem{ProjectID: 1, ScopeID: scope.ID, StageID: stageB.ID, Type: domain.WorkItemTypeTask, Title: "Audit Sessions", Description: "auth cookies", Rank: "a2"})
	if err != nil {
		t.Fatalf("create wi3: %v", err)
	}

	if _, err := itemRepo.Assign(ctx, 1, wi1.ID); err != nil {
		t.Fatalf("assign wi1: %v", err)
	}
	if _, err := itemRepo.Assign(ctx, 1, wi3.ID); err != nil {
		t.Fatalf("assign wi3: %v", err)
	}
	if _, err := itemRepo.Assign(ctx, 2, wi2.ID); err != nil {
		t.Fatalf("assign wi2: %v", err)
	}

	// Pagination: limit=2, offset=1 returns [wi2, wi3] with total=3
	items, total, err := itemRepo.List(ctx, domain.WorkItemFilter{ScopeID: scope.ID, Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("List paginated: %v", err)
	}
	if total != 3 || len(items) != 2 || items[0].ID != wi2.ID || items[1].ID != wi3.ID {
		t.Fatalf("paginated got total=%d items=%+v, want total=3 [%d, %d]", total, items, wi2.ID, wi3.ID)
	}

	// Filter by StageID
	items, total, err = itemRepo.List(ctx, domain.WorkItemFilter{ScopeID: scope.ID, StageID: stageB.ID})
	if err != nil {
		t.Fatalf("List by stage: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != wi3.ID {
		t.Fatalf("stage filter got total=%d items=%+v, want [%d]", total, items, wi3.ID)
	}

	// Filter by AssigneeID
	items, total, err = itemRepo.List(ctx, domain.WorkItemFilter{ScopeID: scope.ID, AssigneeID: 1})
	if err != nil {
		t.Fatalf("List by assignee: %v", err)
	}
	if total != 2 || len(items) != 2 || items[0].ID != wi1.ID || items[1].ID != wi3.ID {
		t.Fatalf("assignee filter got total=%d items=%+v, want [%d, %d]", total, items, wi1.ID, wi3.ID)
	}

	// Filter by Search (case-insensitive across title and description)
	items, total, err = itemRepo.List(ctx, domain.WorkItemFilter{ScopeID: scope.ID, Search: "AUTH"})
	if err != nil {
		t.Fatalf("List by search: %v", err)
	}
	if total != 2 || len(items) != 2 || items[0].ID != wi1.ID || items[1].ID != wi3.ID {
		t.Fatalf("search filter got total=%d items=%+v, want [%d, %d]", total, items, wi1.ID, wi3.ID)
	}
}
