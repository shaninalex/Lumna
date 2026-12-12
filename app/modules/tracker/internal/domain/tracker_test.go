package domain_test

import (
	"errors"
	"testing"
	"time"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
)

func TestNewScope(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	if _, err := domain.NewScope(1, "   ", "", now); !errors.Is(err, domain.ErrEmptyName) {
		t.Fatalf("empty name err = %v, want %v", err, domain.ErrEmptyName)
	}

	sc, err := domain.NewScope(1, "  Board  ", "desc", now)
	if err != nil {
		t.Fatalf("NewScope unexpected err: %v", err)
	}
	if sc.Name != "Board" || sc.ProjectID != 1 || !sc.CreatedAt.Equal(now) {
		t.Fatalf("unexpected scope: %+v", sc)
	}
}

func TestStageConstructorsAndMove(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	if _, err := domain.NewStage(1, "", "", contract.StageCategoryBacklog, "", 0, now); !errors.Is(err, domain.ErrEmptyName) {
		t.Fatalf("empty name err = %v, want %v", err, domain.ErrEmptyName)
	}
	if _, err := domain.NewStage(1, "Todo", "", contract.StageCategory("bogus"), "", 0, now); !errors.Is(err, domain.ErrInvalidStageCategory) {
		t.Fatalf("bad category err = %v, want %v", err, domain.ErrInvalidStageCategory)
	}
	if _, err := domain.NewStage(1, "Todo", "", contract.StageCategoryBacklog, "bad!", 0, now); !errors.Is(err, domain.ErrInvalidRank) {
		t.Fatalf("bad rank err = %v, want %v", err, domain.ErrInvalidRank)
	}
	if _, err := domain.NewStage(1, "Todo", "", contract.StageCategoryBacklog, "a0", -1, now); !errors.Is(err, domain.ErrInvalidWIPLimit) {
		t.Fatalf("negative wip err = %v, want %v", err, domain.ErrInvalidWIPLimit)
	}

	st, err := domain.NewStage(1, "  Todo ", "", contract.StageCategoryBacklog, "", 5, now)
	if err != nil {
		t.Fatalf("NewStage unexpected err: %v", err)
	}
	if st.Name != "Todo" || st.Position != domain.DefaultRank || st.WIPLimit != 5 {
		t.Fatalf("unexpected stage: %+v", st)
	}

	later := now.Add(time.Minute)
	if err := st.MoveInScope(99, "a1", later); !errors.Is(err, domain.ErrStageScopeMismatch) {
		t.Fatalf("wrong scope err = %v, want %v", err, domain.ErrStageScopeMismatch)
	}
	if err := st.MoveInScope(1, "not-a-rank", later); !errors.Is(err, domain.ErrInvalidRank) {
		t.Fatalf("bad rank err = %v, want %v", err, domain.ErrInvalidRank)
	}
	if err := st.MoveInScope(1, "a1", later); err != nil {
		t.Fatalf("MoveInScope unexpected err: %v", err)
	}
	if st.Position != "a1" || !st.UpdatedAt.Equal(later) {
		t.Fatalf("stage not updated: %+v", st)
	}
}

func TestWorkItemInvariants(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	scope1 := domain.Scope{ID: 10, ProjectID: 1}
	scope2 := domain.Scope{ID: 20, ProjectID: 1}
	otherProjScope := domain.Scope{ID: 30, ProjectID: 2}
	stage1 := domain.Stage{ID: 100, ScopeID: 10}
	stage2 := domain.Stage{ID: 200, ScopeID: 20}

	// NewWorkItem invariants
	if _, err := domain.NewWorkItem(99, scope1, stage1, "Task", "", "", time.Time{}, now); !errors.Is(err, domain.ErrScopeProjectMismatch) {
		t.Fatalf("scope/project mismatch err = %v, want %v", err, domain.ErrScopeProjectMismatch)
	}
	if _, err := domain.NewWorkItem(1, scope1, stage2, "Task", "", "", time.Time{}, now); !errors.Is(err, domain.ErrStageScopeMismatch) {
		t.Fatalf("stage/scope mismatch err = %v, want %v", err, domain.ErrStageScopeMismatch)
	}
	if _, err := domain.NewWorkItem(1, scope1, stage1, "   ", "", "", time.Time{}, now); !errors.Is(err, domain.ErrEmptyTitle) {
		t.Fatalf("empty title err = %v, want %v", err, domain.ErrEmptyTitle)
	}
	if _, err := domain.NewWorkItem(1, scope1, stage1, "Task", "", "1.5", time.Time{}, now); !errors.Is(err, domain.ErrInvalidRank) {
		t.Fatalf("invalid rank err = %v, want %v", err, domain.ErrInvalidRank)
	}

	wi, err := domain.NewWorkItem(1, scope1, stage1, "  Build auth ", "desc", "", time.Time{}, now)
	if err != nil {
		t.Fatalf("NewWorkItem unexpected err: %v", err)
	}
	if wi.Title != "Build auth" || wi.Rank != domain.DefaultRank || wi.ScopeID != 10 || wi.StageID != 100 {
		t.Fatalf("unexpected work item: %+v", wi)
	}

	// UpdateContent
	later := now.Add(time.Minute)
	if err := wi.UpdateContent("  ", "body", later); !errors.Is(err, domain.ErrEmptyTitle) {
		t.Fatalf("empty title update err = %v, want %v", err, domain.ErrEmptyTitle)
	}
	if err := wi.UpdateContent("Updated", "new desc", later); err != nil {
		t.Fatalf("UpdateContent unexpected err: %v", err)
	}
	if wi.Title != "Updated" || wi.Description != "new desc" || !wi.UpdatedAt.Equal(later) {
		t.Fatalf("work item not updated: %+v", wi)
	}

	// MoveInScope
	if err := wi.MoveInScope(scope2, "a1", later); !errors.Is(err, domain.ErrScopeItemMismatch) {
		t.Fatalf("move wrong scope err = %v, want %v", err, domain.ErrScopeItemMismatch)
	}
	if err := wi.MoveInScope(scope1, "a0V", later); err != nil {
		t.Fatalf("MoveInScope unexpected err: %v", err)
	}
	if wi.Rank != "a0V" {
		t.Fatalf("rank = %q, want a0V", wi.Rank)
	}

	// TransferTo
	if err := wi.TransferTo(scope2, stage1, "a1", later); !errors.Is(err, domain.ErrStageScopeMismatch) {
		t.Fatalf("transfer stage/scope mismatch err = %v, want %v", err, domain.ErrStageScopeMismatch)
	}
	if err := wi.TransferTo(otherProjScope, domain.Stage{ID: 300, ScopeID: 30}, "a1", later); !errors.Is(err, domain.ErrItemScopeProjectMismatch) {
		t.Fatalf("transfer cross-project err = %v, want %v", err, domain.ErrItemScopeProjectMismatch)
	}
	if err := wi.TransferTo(scope2, stage2, "a2", later); err != nil {
		t.Fatalf("TransferTo unexpected err: %v", err)
	}
	if wi.ScopeID != 20 || wi.StageID != 200 || wi.Rank != "a2" {
		t.Fatalf("unexpected transferred work item: %+v", wi)
	}
}
