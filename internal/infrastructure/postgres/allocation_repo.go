package postgres

import (
	"cloud-allocator/internal/domain/allocation"
	"context"
)

type AllocationRepository struct {
	db Querier
}

func NewAllocationRepository(db Querier) allocation.Repository {
	return &AllocationRepository{
		db: db,
	}
}

func (r *AllocationRepository) CreateAllocation(ctx context.Context, allocation allocation.Allocation) error {
	sql := `
		insert into allocations (id, tenant_id, node_id, cpu, ram, disk, status, expires_at)
		values ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(
		ctx,
		sql,
		allocation.ID,
		allocation.TenantID,
		allocation.NodeID,
		allocation.Resources.CPU,
		allocation.Resources.RAM,
		allocation.Resources.Disk,
		allocation.Status,
		allocation.ExpiresAt,
	)

	if err != nil {
		return err
	}

	return nil
}
