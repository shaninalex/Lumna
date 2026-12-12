package storage

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkingItemRepo struct {
	db *database.DB
}

var _ domain.WorkingItemRepo = (*WorkingItemRepo)(nil)

func NewWorkingItemRepo(db *database.DB) *WorkingItemRepo {
	return &WorkingItemRepo{
		db: db,
	}
}

func workItemToRecord(wi domain.WorkItem) workItemRecord {
	return workItemRecord{
		ID:          wi.ID,
		ProjectID:   wi.ProjectID,
		Type:        string(wi.Type),
		ParentID:    sql.NullInt64{Int64: int64(wi.ParentID), Valid: wi.ParentID != 0},
		Title:       wi.Title,
		Description: sql.NullString{String: wi.Description, Valid: wi.Description != ""},
		ScopeID:     sql.NullInt64{Int64: int64(wi.ScopeID), Valid: wi.ScopeID != 0},
		StageID:     sql.NullInt64{Int64: int64(wi.StageID), Valid: wi.StageID != 0},
		Rank:        wi.Rank,
		CreatedAt:   wi.CreatedAt,
		UpdatedAt:   sql.NullTime{Time: wi.UpdatedAt, Valid: !wi.UpdatedAt.IsZero()},
		DueTo:       sql.NullTime{Time: wi.DueTo, Valid: !wi.DueTo.IsZero()},
	}
}

func (s *WorkingItemRepo) Create(ctx context.Context, wi domain.WorkItem) (domain.WorkItem, error) {
	record := workItemToRecord(wi)
	record.ID = 0
	if err := gorm.G[workItemRecord](s.db.From(ctx)).Create(ctx, &record); err != nil {
		return domain.WorkItem{}, err
	}
	created := workItemToDomain(record)
	created.AssigneeIDs = wi.AssigneeIDs
	return created, nil
}

func (s *WorkingItemRepo) Update(ctx context.Context, wi domain.WorkItem) error {
	if wi.ID == 0 {
		return errors.New("work item id is required to update a work item")
	}
	record := workItemToRecord(wi)
	res := s.db.From(ctx).Save(&record)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrWorkItemNotFound
	}
	return nil
}

func (s *WorkingItemRepo) Get(ctx context.Context, itemId int) (domain.WorkItem, error) {
	record, err := gorm.G[workItemRecord](s.db.From(ctx)).
		Preload("Assignees", nil).
		Where("id = ?", itemId).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.WorkItem{}, domain.ErrWorkItemNotFound
	}
	if err != nil {
		return domain.WorkItem{}, err
	}
	return workItemToDomain(record), nil
}

func (s *WorkingItemRepo) List(ctx context.Context, filter domain.WorkItemFilter) ([]domain.WorkItem, int64, error) {
	q := s.db.From(ctx).Model(&workItemRecord{})

	if filter.ScopeID > 0 {
		q = q.Where("work_items.scope_id = ?", filter.ScopeID)
	}
	if filter.ProjectID > 0 {
		q = q.Where("work_items.project_id = ?", filter.ProjectID)
	}
	if filter.StageID > 0 {
		q = q.Where("work_items.stage_id = ?", filter.StageID)
	}
	if filter.AssigneeID > 0 {
		q = q.Where(
			"EXISTS (SELECT 1 FROM work_items_assignees WHERE work_items_assignees.work_item_id = work_items.id AND work_items_assignees.identity_id = ?)",
			filter.AssigneeID,
		)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		q = q.Where("LOWER(work_items.title) LIKE ? OR LOWER(COALESCE(work_items.description, '')) LIKE ?", pattern, pattern)
	}

	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit > 0 {
		q = q.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		q = q.Offset(filter.Offset)
	}

	var records []workItemRecord
	if err := q.Preload("Assignees").
		Order("work_items.rank ASC, work_items.id ASC").
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	return workItemsToDomain(records), total, nil
}

func (s *WorkingItemRepo) ListIDsByStage(ctx context.Context, stageID int) ([]int, error) {
	var ids []int
	err := s.db.From(ctx).
		Model(&workItemRecord{}).
		Where("stage_id = ?", stageID).
		Order("rank ASC, id ASC").
		Pluck("id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (s *WorkingItemRepo) Assign(ctx context.Context, identityID, itemID int) (bool, error) {
	record := workItemAssignRecord{WorkItemID: itemID, IdentityID: identityID}
	res := s.db.From(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&record)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (s *WorkingItemRepo) Unassign(ctx context.Context, identityID, itemID int) (bool, error) {
	res := s.db.From(ctx).
		Where("work_item_id = ? AND identity_id = ?", itemID, identityID).
		Delete(&workItemAssignRecord{})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func (s *WorkingItemRepo) Delete(ctx context.Context, itemId int) error {
	r, err := gorm.G[workItemRecord](s.db.From(ctx)).
		Where("id = ?", itemId).
		Delete(ctx)
	if err != nil {
		return err
	}
	if r == 0 {
		return domain.ErrWorkItemNotFound
	}
	return nil
}

func (s *WorkingItemRepo) BatchDelete(ctx context.Context, itemIds []int) error {
	if len(itemIds) == 0 {
		return nil
	}
	_, err := gorm.G[workItemRecord](s.db.From(ctx)).
		Where("id IN ?", itemIds).
		Delete(ctx)
	return err
}
