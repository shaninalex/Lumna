package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	identityc "gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
)

type WorkItemAssign struct {
	items    domain.WorkingItemRepo
	profiler identityc.Profiler
	bus      *bus.EventBus
}

func NewWorkItemAssign(items domain.WorkingItemRepo, profiler identityc.Profiler, bus *bus.EventBus) *WorkItemAssign {
	return &WorkItemAssign{
		items:    items,
		profiler: profiler,
		bus:      bus,
	}
}

func (s *WorkItemAssign) Handle(ctx context.Context, cmd contract.WorkItemAssign) (bool, error) {
	if _, err := s.items.Get(ctx, cmd.WorkItemId); err != nil {
		return false, err
	}
	if _, err := s.profiler.ByID(ctx, cmd.IdentityId); err != nil {
		return false, err
	}

	assigned, err := s.items.Assign(ctx, cmd.IdentityId, cmd.WorkItemId)
	if err != nil {
		return false, err
	}
	if assigned {
		if err := s.bus.Publish(ctx, contract.WorkItemAssigned{
			WorkItemId: cmd.WorkItemId,
			AssigneeId: cmd.IdentityId,
			ActorId:    actorID(ctx),
		}); err != nil {
			return false, err
		}
	}

	return assigned, nil
}
