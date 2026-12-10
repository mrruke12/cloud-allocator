package node

import (
	"cloud-allocator/internal/domain/resource"
	"time"
	"uuid"
)

type Node struct {
	ID        uuid.UUID
	Name      string
	Capacity  resource.Resources
	Used      resource.Resources
	Status    Status
	CreatedAt time.Time
	UpdatetAt time.Time
}
