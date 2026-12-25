package postgres

import (
	"cloud-allocator/internal/domain/allocation"
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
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

func (r *AllocationRepository) GetForUpdate(ctx context.Context, allocationID uuid.UUID) (allocation.Allocation, error) {
	sql := `
		select id, tenant_id, node_id, cpu, ram, disk, status, expires_at, created_at
		from allocations
		where id = $1
		for update
	`

	var alloc allocation.Allocation
	err := r.db.QueryRow(ctx, sql, allocationID).Scan(
		&alloc.ID,
		&alloc.TenantID,
		&alloc.NodeID,
		&alloc.Resources.CPU,
		&alloc.Resources.RAM,
		&alloc.Resources.Disk,
		&alloc.Status,
		&alloc.ExpiresAt,
		&alloc.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return allocation.Allocation{}, allocation.ErrorNotFound
		}

		return allocation.Allocation{}, err
	}

	return alloc, nil
}

func (r *AllocationRepository) Update(ctx context.Context, alloc allocation.Allocation) error {
	sql := `
		update allocations
		set status = $1
		where id = $2
	`

	tag, err := r.db.Exec(
		ctx, sql,
		alloc.Status,
		alloc.ID,
	)

	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return allocation.ErrorNotFound
	}

	return nil
}
