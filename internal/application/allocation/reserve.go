package allocation

import (
	"cloud-allocator/internal/domain/allocation"
	"cloud-allocator/internal/domain/resource"
	"context"
	"time"
	"uuid"
)

type ReserveCommand struct {
	TenantID  uuid.UUID
	Resources resource.Resources
}

type ReserveResult struct {
	AllocationID uuid.UUID
	NodeID       uuid.UUID
	ExpiresAt    time.Time
}

const RESERVATION_TTL = 5 * time.Minute

func (s *UseCase) Reserve(ctx context.Context, cmd ReserveCommand) (ReserveResult, error) {
	if err := cmd.Resources.ValidateNotEmpty(); err != nil {
		return ReserveResult{}, err
	}

	var alloc allocation.Allocation
	err := s.txManager.WithTransaction(ctx, func(ctx context.Context, provider *ServiceProvider) error {
		err := provider.TenantRepo.ReserveQuota(ctx, cmd.TenantID, cmd.Resources)
		if err != nil {
			return err
		}

		nodeID, err := provider.NodeRepo.ReserveResources(ctx, cmd.Resources)
		if err != nil {
			return err
		}

		alloc, err = allocation.NewAllocation(cmd.TenantID, nodeID, cmd.Resources, RESERVATION_TTL)
		if err != nil {
			return err
		}
		return provider.AllocationRepo.CreateAllocation(ctx, alloc)
	})

	if err != nil {
		return ReserveResult{}, err
	}

	return ReserveResult{
		AllocationID: alloc.ID,
		NodeID:       alloc.ID,
		ExpiresAt:    alloc.ExpiresAt,
	}, nil
}
