package tenant

import (
	"cloud-allocator/internal/domain/resource"
	"time"
	"uuid"
)

type Tenant struct {
	ID        uuid.UUID
	Name      string
	Quota     resource.Resources
	Used      resource.Resources
	CreatedAt time.Time
	UpdatedAt time.Time
}
