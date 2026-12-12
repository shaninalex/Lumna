package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
)

type WorkItemList struct {
	repo  domain.WorkingItemRepo
	clock clock.Clock
}

func NewWorkItemList(repo domain.WorkingItemRepo, clock clock.Clock) *WorkItemList {
	return &WorkItemList{
		repo:  repo,
		clock: clock,
	}
}

const (
	defaultWorkItemListLimit = 100
	maxWorkItemListLimit     = 500
)

func (s *WorkItemList) Handle(ctx context.Context, q contract.WorkItemList) (contract.WorkItemListView, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = defaultWorkItemListLimit
	} else if limit > maxWorkItemListLimit {
		limit = maxWorkItemListLimit
	}

	offset := max(q.Offset, 0)

	results, total, err := s.repo.List(ctx, domain.WorkItemFilter{
		ScopeID:    q.ScopeId,
		ProjectID:  q.ProjectId,
		StageID:    q.StageId,
		AssigneeID: q.AssigneeId,
		Search:     q.Search,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		return contract.WorkItemListView{}, err
	}

	return contract.WorkItemListView{
		Items:  toWorkItemViews(results),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}
