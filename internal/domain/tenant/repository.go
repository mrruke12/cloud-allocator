package tenant

import (
	"cloud-allocator/internal/domain/resource"
	"context"
	"uuid"
)

type Repository interface {
	ReserveQuota(ctx context.Context, tenantID uuid.UUID, resources resource.Resources) error
}
