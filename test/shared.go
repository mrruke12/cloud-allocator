package test

import (
	"cloud-allocator/internal/domain/allocation"
	"cloud-allocator/internal/domain/node"
	"cloud-allocator/internal/domain/resource"
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/go-openapi/testify/require"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CleanTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	require.NoError(t, TruncateTables(pool))
}

func InsertTenant(
	t *testing.T,
	pool *pgxpool.Pool,
	quota resource.Resources,
	used resource.Resources,
) uuid.UUID {
	t.Helper()

	id := uuid.New()

	_, err := pool.Exec(
		context.Background(),
		`
		INSERT INTO tenants (
			id,
			name,
			quota_cpu,
			quota_ram,
			quota_disk,
			used_cpu,
			used_ram,
			used_disk
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
		id,
		"test-tenant-"+id.String(),
		quota.CPU,
		quota.RAM,
		quota.Disk,
		used.CPU,
		used.RAM,
		used.Disk,
	)

	require.NoError(t, err)

	return id
}

func GetTenantUsage(
	t *testing.T,
	pool *pgxpool.Pool,
	tenantID uuid.UUID,
) resource.Resources {
	t.Helper()

	var used resource.Resources

	err := pool.QueryRow(
		context.Background(),
		`
		SELECT used_cpu, used_ram, used_disk
		FROM tenants
		WHERE id = $1
		`,
		tenantID,
	).Scan(
		&used.CPU,
		&used.RAM,
		&used.Disk,
	)

	require.NoError(t, err)

	return used
}

func RequireTenantUsage(
	t *testing.T,
	pool *pgxpool.Pool,
	tenantID uuid.UUID,
	expected resource.Resources,
) {
	t.Helper()

	require.Equal(t, expected, GetTenantUsage(t, pool, tenantID))
}

func InsertNode(
	t *testing.T,
	pool *pgxpool.Pool,
	capacity resource.Resources,
	used resource.Resources,
) uuid.UUID {
	t.Helper()

	id := uuid.New()

	_, err := pool.Exec(
		context.Background(),
		`
		INSERT INTO nodes (
			id,
			name,
			capacity_cpu,
			capacity_ram,
			capacity_disk,
			used_cpu,
			used_ram,
			used_disk,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`,
		id,
		"test-node-"+id.String(),
		capacity.CPU,
		capacity.RAM,
		capacity.Disk,
		used.CPU,
		used.RAM,
		used.Disk,
		node.StatusActive,
	)

	require.NoError(t, err)

	return id
}

func GetNodeUsage(
	t *testing.T,
	pool *pgxpool.Pool,
	nodeID uuid.UUID,
) resource.Resources {
	t.Helper()

	var used resource.Resources

	err := pool.QueryRow(
		context.Background(),
		`
		SELECT used_cpu, used_ram, used_disk
		FROM nodes
		WHERE id = $1
		`,
		nodeID,
	).Scan(
		&used.CPU,
		&used.RAM,
		&used.Disk,
	)

	require.NoError(t, err)

	return used
}

func RequireNodeUsage(
	t *testing.T,
	pool *pgxpool.Pool,
	nodeID uuid.UUID,
	expected resource.Resources,
) {
	t.Helper()

	require.Equal(t, expected, GetNodeUsage(t, pool, nodeID))
}

func LockNode(
	t *testing.T,
	pool *pgxpool.Pool,
	nodeIDs ...uuid.UUID,
) {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	tx, err := pool.Begin(ctx)
	require.NoError(t, err)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		require.NoError(t, tx.Rollback(ctx))
	})

	for _, nodeID := range nodeIDs {
		var id uuid.UUID

		err := tx.QueryRow(
			ctx,
			`
			SELECT id
			FROM nodes
			WHERE id = $1
			FOR UPDATE
			`,
			nodeID,
		).Scan(&id)

		require.NoError(t, err)
	}
}

func InsertAllocation(
	t *testing.T,
	pool *pgxpool.Pool,
) allocation.Allocation {
	t.Helper()

	capacity := resource.Resources{
		CPU: 10, RAM: 100, Disk: 1000,
	}

	resources := resource.Resources{
		CPU: 2, RAM: 30, Disk: 400,
	}

	tenantID := InsertTenant(t, pool, capacity, resources)
	nodeID := InsertNode(t, pool, capacity, resources)

	return allocation.Allocation{
		ID:        uuid.New(),
		TenantID:  tenantID,
		NodeID:    nodeID,
		Resources: resources,
		Status:    allocation.StatusReserved,
		ExpiresAt: time.Now().UTC().
			Add(time.Hour).
			Truncate(time.Microsecond),
	}
}

func GetAllocation(
	t *testing.T,
	pool *pgxpool.Pool,
	id uuid.UUID,
) allocation.Allocation {
	t.Helper()

	var a allocation.Allocation

	err := pool.QueryRow(
		context.Background(),
		`
		SELECT
			id,
			tenant_id,
			node_id,
			cpu,
			ram,
			disk,
			status,
			expires_at,
			created_at
		FROM allocations
		WHERE id = $1
		`,
		id,
	).Scan(
		&a.ID,
		&a.TenantID,
		&a.NodeID,
		&a.Resources.CPU,
		&a.Resources.RAM,
		&a.Resources.Disk,
		&a.Status,
		&a.ExpiresAt,
		&a.CreatedAt,
	)

	require.NoError(t, err)

	return a
}

func RequireAllocationNotExists(
	t *testing.T,
	pool *pgxpool.Pool,
	id uuid.UUID,
) {
	t.Helper()

	var exists bool

	err := pool.QueryRow(
		context.Background(),
		`
		SELECT EXISTS (
			SELECT 1
			FROM allocations
			WHERE id = $1
		)
		`,
		id,
	).Scan(&exists)

	require.NoError(t, err)
	require.False(t, exists)
}

func GetDatabaseTime(
	t *testing.T,
	pool *pgxpool.Pool,
) time.Time {
	t.Helper()

	var now time.Time

	err := pool.QueryRow(
		context.Background(),
		`SELECT clock_timestamp()`,
	).Scan(&now)

	require.NoError(t, err)

	return now
}
