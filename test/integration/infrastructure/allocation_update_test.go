//go:build integration

package infrastructure

import (
	"cloud-allocator/internal/domain/allocation"
	"cloud-allocator/internal/domain/resource"
	"cloud-allocator/internal/infrastructure/postgres"
	"cloud-allocator/test"
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestUpdateAllocation(t *testing.T) {
	repo := postgres.NewAllocationRepository(pool)

	for _, status := range []allocation.Status{
		allocation.StatusReserved, allocation.StatusExpired,
		allocation.StatusCancelled, allocation.StatusAllocated, allocation.StatusReleased,
	} {
		t.Run(string(status), func(t *testing.T) {
			test.CleanTables(t, pool)
			ctx := allocationTestContext(t)
			expected := persistTestAllocation(t, ctx)
			other := persistTestAllocation(t, ctx)

			updated := expected
			updated.Status = status
			// Only status is mutable, even when other input fields differ.
			updated.TenantID = other.TenantID
			updated.NodeID = other.NodeID
			updated.Resources = resource.Resources{CPU: 1, RAM: 2, Disk: 3}
			updated.ExpiresAt = expected.ExpiresAt.Add(time.Hour)
			updated.CreatedAt = expected.CreatedAt.Add(-time.Hour)

			require.NoError(t, repo.Update(ctx, updated))
			expected.Status = status
			require.Equal(t, expected, test.GetAllocation(t, pool, expected.ID))
			require.Equal(t, other, test.GetAllocation(t, pool, other.ID))
			test.RequireTenantUsage(t, pool, expected.TenantID, expected.Resources)
			test.RequireNodeUsage(t, pool, expected.NodeID, expected.Resources)
		})
	}

	t.Run("allocation not found", func(t *testing.T) {
		test.CleanTables(t, pool)
		ctx := allocationTestContext(t)
		a := persistTestAllocation(t, ctx)
		missing := a
		missing.ID = uuid.New()
		missing.Status = allocation.StatusAllocated

		require.ErrorIs(t, repo.Update(ctx, missing), allocation.ErrorNotFound)
		test.RequireAllocationNotExists(t, pool, missing.ID)
		require.Equal(t, a, test.GetAllocation(t, pool, a.ID))
	})

	t.Run("invalid database status leaves record unchanged", func(t *testing.T) {
		test.CleanTables(t, pool)
		ctx := allocationTestContext(t)
		a := persistTestAllocation(t, ctx)
		invalid := a
		invalid.Status = allocation.Status("invalid")

		require.Error(t, repo.Update(ctx, invalid))
		require.Equal(t, a, test.GetAllocation(t, pool, a.ID))
	})
}

func TestGetAllocationForUpdate(t *testing.T) {
	t.Run("allocation not found", func(t *testing.T) {
		test.CleanTables(t, pool)
		ctx := allocationTestContext(t)
		tx := beginAllocationTestTx(t, ctx)
		_, err := postgres.NewAllocationRepository(tx).GetForUpdate(ctx, uuid.New())
		require.ErrorIs(t, err, allocation.ErrorNotFound)
	})

	for _, commit := range []bool{true, false} {
		name := "rollback"
		if commit {
			name = "commit"
		}
		t.Run(name+" releases row lock and controls update persistence", func(t *testing.T) {
			test.CleanTables(t, pool)
			ctx := allocationTestContext(t)
			expected := persistTestAllocation(t, ctx)
			other := persistTestAllocation(t, ctx)
			tx := beginAllocationTestTx(t, ctx)
			repo := postgres.NewAllocationRepository(tx)

			actual, err := repo.GetForUpdate(ctx, expected.ID)
			require.NoError(t, err)
			require.Equal(t, expected, actual)

			// A separate transaction can lock another row, but not this one.
			contender := beginAllocationTestTx(t, ctx)
			var id uuid.UUID
			require.NoError(t, contender.QueryRow(ctx,
				`SELECT id FROM allocations WHERE id = $1 FOR UPDATE NOWAIT`, other.ID,
			).Scan(&id))
			err = contender.QueryRow(ctx,
				`SELECT id FROM allocations WHERE id = $1 FOR UPDATE NOWAIT`, expected.ID,
			).Scan(&id)
			var pgErr *pgconn.PgError
			require.ErrorAs(t, err, &pgErr)
			require.Equal(t, "55P03", pgErr.Code)
			require.NoError(t, contender.Rollback(ctx))

			actual.Status = allocation.StatusAllocated
			require.NoError(t, repo.Update(ctx, actual))
			// Uncommitted status must remain invisible outside the transaction.
			require.Equal(t, expected, test.GetAllocation(t, pool, expected.ID))
			if commit {
				require.NoError(t, tx.Commit(ctx))
				expected.Status = allocation.StatusAllocated
			} else {
				require.NoError(t, tx.Rollback(ctx))
			}

			next := beginAllocationTestTx(t, ctx)
			_, err = next.Exec(ctx, `SET LOCAL lock_timeout = '1s'`)
			require.NoError(t, err)
			actual, err = postgres.NewAllocationRepository(next).GetForUpdate(ctx, expected.ID)
			require.NoError(t, err)
			require.Equal(t, expected, actual)
			require.Equal(t, expected, test.GetAllocation(t, pool, expected.ID))
			test.RequireTenantUsage(t, pool, expected.TenantID, expected.Resources)
			test.RequireNodeUsage(t, pool, expected.NodeID, expected.Resources)
		})
	}

	t.Run("waits for an existing row lock", func(t *testing.T) {
		test.CleanTables(t, pool)
		ctx := allocationTestContext(t)
		a := persistTestAllocation(t, ctx)
		owner := beginAllocationTestTx(t, ctx)
		_, err := owner.Exec(ctx, `SELECT id FROM allocations WHERE id = $1 FOR UPDATE`, a.ID)
		require.NoError(t, err)

		waiter := beginAllocationTestTx(t, ctx)
		_, err = waiter.Exec(ctx, `SET LOCAL lock_timeout = '200ms'`)
		require.NoError(t, err)
		_, err = postgres.NewAllocationRepository(waiter).GetForUpdate(ctx, a.ID)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		require.Equal(t, "55P03", pgErr.Code)
	})
}

func allocationTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func persistTestAllocation(t *testing.T, ctx context.Context) allocation.Allocation {
	t.Helper()
	a := test.InsertAllocation(t, pool)
	require.NoError(t, postgres.NewAllocationRepository(pool).CreateAllocation(ctx, a))
	return test.GetAllocation(t, pool, a.ID)
}

func beginAllocationTestTx(t *testing.T, ctx context.Context) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := tx.Rollback(cleanupCtx)
		if err != nil {
			require.ErrorIs(t, err, pgx.ErrTxClosed)
		}
	})
	return tx
}
