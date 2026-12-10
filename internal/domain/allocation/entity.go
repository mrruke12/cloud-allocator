package allocation

import (
	"cloud-allocator/internal/domain/resource"
	"time"
	"uuid"
)

type Allocation struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	NodeID    uuid.UUID
	Resources resource.Resources
	Status    Status
	ExpiresAt time.Time
	CreatedAt time.Time
}
