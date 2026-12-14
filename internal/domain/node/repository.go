package node

import (
	"cloud-allocator/internal/domain/resource"
	"context"
	"uuid"
)

type Repository interface {
	ReserveResources(ctx context.Context, resources resource.Resources) (uuid.UUID, error)
}
