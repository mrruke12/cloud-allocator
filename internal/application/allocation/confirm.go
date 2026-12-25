package allocation

import (
	"cloud-allocator/internal/domain/allocation"
	"context"
	"uuid"
)

func (u *UseCase) Confirm(ctx context.Context, allocationID uuid.UUID) error {
	return u.txManager.WithTransaction(ctx, func(ctx context.Context, provider *ServiceProvider) error {
		alloc, err := provider.AllocationRepo.GetForUpdate(ctx, allocationID)
		if err != nil {
			return err
		}

		if alloc.Status == allocation.StatusAllocated {
			return nil
		}

		if err := alloc.ChangeStatus(allocation.StatusAllocated); err != nil {
			return err
		}

		return provider.AllocationRepo.Update(ctx, alloc)
	})
}
