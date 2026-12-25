package allocation

import (
	"context"
	"uuid"
)

type Repository interface {
	CreateAllocation(ctx context.Context, allocation Allocation) error
	GetForUpdate(ctx context.Context, allocationID uuid.UUID) (Allocation, error)
	Update(ctx context.Context, allocation Allocation) error
}
