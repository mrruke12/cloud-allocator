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

func NewTenant(name string, quota, used resource.Resources) (Tenant, error) {
	if used.CPU > quota.CPU ||
		used.RAM > quota.RAM ||
		used.Disk > quota.Disk {
		return Tenant{}, resource.ErrorExceedingResources
	}

	return Tenant{
		ID:    uuid.NewV7(),
		Name:  name,
		Quota: quota,
		Used:  used,
	}, nil
}
