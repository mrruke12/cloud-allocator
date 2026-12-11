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
	UpdatedAt time.Time
}

func NewNode(name string, capacity, used resource.Resources) (Node, error) {
	if used.CPU > capacity.CPU ||
		used.RAM > capacity.RAM ||
		used.Disk > capacity.Disk {
		return Node{}, resource.ErrorExceedingResources
	}

	return Node{
		ID:       uuid.NewV7(),
		Name:     name,
		Capacity: capacity,
		Used:     used,
		Status:   StatusActive,
	}, nil
}

func (n *Node) ChangeStatus(to Status) error {
	if err := transitions.CanTransit(n.Status, to); err != nil {
		return err
	}

	n.Status = to
	return nil
}
