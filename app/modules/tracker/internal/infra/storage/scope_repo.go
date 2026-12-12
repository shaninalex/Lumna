package storage

import (
	"context"
	"database/sql"
	"errors"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gorm.io/gorm"
)

type ScopeRepo struct {
	db *database.DB
}

var _ domain.ScopeRepo = (*ScopeRepo)(nil)

func NewScopeRepo(db *database.DB) *ScopeRepo {
	return &ScopeRepo{
		db: db,
	}
}

func scopeToRecord(scope domain.Scope) scopeRecord {
	return scopeRecord{
		ID:          scope.ID,
		ProjectID:   scope.ProjectID,
		Name:        scope.Name,
		Description: sql.NullString{String: scope.Description, Valid: scope.Description != ""},
		CreatedAt:   scope.CreatedAt,
		UpdatedAt:   sql.NullTime{Time: scope.UpdatedAt, Valid: !scope.UpdatedAt.IsZero()},
	}
}

func (s *ScopeRepo) Create(ctx context.Context, scope domain.Scope) (domain.Scope, error) {
	record := scopeToRecord(scope)
	record.ID = 0
	if err := gorm.G[scopeRecord](s.db.From(ctx)).Create(ctx, &record); err != nil {
		return domain.Scope{}, err
	}
	return scopeRecordToDomain(record), nil
}

func (s *ScopeRepo) Update(ctx context.Context, scope domain.Scope) error {
	if scope.ID == 0 {
		return errors.New("scope id is required to update a scope")
	}
	record := scopeToRecord(scope)
	res := s.db.From(ctx).Save(&record)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrScopeNotFound
	}
	return nil
}

func (s *ScopeRepo) ListByProject(ctx context.Context, projectId int) ([]domain.Scope, error) {
	records, err := gorm.G[scopeRecord](s.db.From(ctx)).
		Preload("Stages", func(db gorm.PreloadBuilder) error {
			db.Order("position ASC, id ASC")
			return nil
		}).
		Where("project_id = ?", projectId).
		Order("created_at ASC, id ASC").
		Find(ctx)
	if err != nil {
		return nil, err
	}
	scopes := make([]domain.Scope, len(records))
	for i, record := range records {
		scopes[i] = scopeRecordToDomain(record)
	}
	return scopes, nil
}

func (s *ScopeRepo) Get(ctx context.Context, scopeId int) (domain.Scope, error) {
	record, err := gorm.G[scopeRecord](s.db.From(ctx)).
		Preload("Stages", func(db gorm.PreloadBuilder) error {
			db.Order("position ASC, id ASC")
			return nil
		}).
		Where("id = ?", scopeId).
		First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Scope{}, domain.ErrScopeNotFound
	}
	if err != nil {
		return domain.Scope{}, err
	}
	return scopeRecordToDomain(record), nil
}
