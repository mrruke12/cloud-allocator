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

func NewAllocation(tenantID, nodeID uuid.UUID, resources resource.Resources, expiresIn time.Duration) (Allocation, error) {
	if err := resources.ValidateNotEmpty(); err != nil {
		return Allocation{}, err
	}

	if expiresIn < 0 {
		return Allocation{}, ErrorNegativeExpiration
	}

	return Allocation{
		ID:        uuid.NewV7(),
		TenantID:  tenantID,
		NodeID:    nodeID,
		Resources: resources,
		Status:    StatusReserved,
		ExpiresAt: time.Now().Add(expiresIn),
	}, nil
}

func (a *Allocation) ChangeStatus(to Status) error {
	if err := transitions.CanTransit(a.Status, to); err != nil {
		return err
	}

	a.Status = StatusExpired
	return nil
}
