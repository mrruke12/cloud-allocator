package postgres

import (
	"cloud-allocator/internal/domain/node"
	"cloud-allocator/internal/domain/resource"
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
)

type NodeRepository struct {
	db Querier
}

func NewNodeRepository(db Querier) node.Repository {
	return &NodeRepository{
		db: db,
	}
}

func (r *NodeRepository) ReserveResources(ctx context.Context, resources resource.Resources) (uuid.UUID, error) {
	sql := `
		with available as (
			select id from nodes
			where 
				$1 <= capacity_cpu - used_cpu
				and $2 <= capacity_ram - used_ram
				and $3 <= capacity_disk - used_disk
			for update skip locked
			limit 1
		),
		updated as (
			update nodes as n
			set 
				used_cpu = n.used_cpu + $1,
				used_ram = n.used_ram + $2,
				used_disk = n.used_disk + $3,
				updated_at = now()
			from available as a
			where n.id = a.id
			returning n.id
		)
		select id from updated
	`

	row := r.db.QueryRow(ctx, sql, resources.CPU, resources.RAM, resources.Disk)

	var id uuid.UUID
	if err := row.Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil(), node.ErrorNoSuitableNodes
		}

		return uuid.Nil(), err
	}

	return id, nil
}
