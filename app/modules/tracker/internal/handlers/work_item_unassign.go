package handlers

import (
	"context"

	"gitlab.com/shaninalex/lumna/app/core/bus"
	identityc "gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker/internal/domain"
)

type WorkItemUnassign struct {
	items    domain.WorkingItemRepo
	profiler identityc.Profiler
	bus      *bus.EventBus
}

func NewWorkItemUnassign(items domain.WorkingItemRepo, profiler identityc.Profiler, bus *bus.EventBus) *WorkItemUnassign {
	return &WorkItemUnassign{
		items:    items,
		profiler: profiler,
		bus:      bus,
	}
}

func (s *WorkItemUnassign) Handle(ctx context.Context, cmd contract.WorkItemUnassign) (bool, error) {
	if _, err := s.items.Get(ctx, cmd.WorkItemId); err != nil {
		return false, err
	}
	if _, err := s.profiler.ByID(ctx, cmd.IdentityId); err != nil {
		return false, err
	}

	removed, err := s.items.Unassign(ctx, cmd.IdentityId, cmd.WorkItemId)
	if err != nil {
		return false, err
	}
	if removed {
		if err := s.bus.Publish(ctx, contract.WorkItemUnassigned{
			WorkItemId: cmd.WorkItemId,
			AssigneeId: cmd.IdentityId,
			ActorId:    actorID(ctx),
		}); err != nil {
			return false, err
		}
	}

	return removed, nil
}
