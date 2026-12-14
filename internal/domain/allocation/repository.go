package allocation

import (
	"context"
)

type Repository interface {
	CreateAllocation(ctx context.Context, allocation Allocation) error
}
