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

	"github.com/stretchr/testify/require"
)

func TestCreateAllocation(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewAllocationRepository(pool)

	t.Run("persists allocation", func(t *testing.T) {
		test.CleanTables(t, pool)

		a := test.InsertAllocation(t, pool)

		a.CreatedAt = time.Date(
			2000, 1, 1, 0, 0, 0, 0, time.UTC,
		)

		before := test.GetDatabaseTime(t, pool)

		err := repo.CreateAllocation(ctx, a)

		require.NoError(t, err)

		after := test.GetDatabaseTime(t, pool)
		actual := test.GetAllocation(t, pool, a.ID)

		require.Equal(t, a.ID, actual.ID)
		require.Equal(t, a.TenantID, actual.TenantID)
		require.Equal(t, a.NodeID, actual.NodeID)
		require.Equal(t, a.Resources, actual.Resources)
		require.Equal(t, a.Status, actual.Status)
		require.True(t, a.ExpiresAt.Equal(actual.ExpiresAt))

		require.False(t, actual.CreatedAt.IsZero())
		require.False(t, actual.CreatedAt.Before(before))
		require.False(t, actual.CreatedAt.After(after))

		test.RequireTenantUsage(t, pool, a.TenantID, a.Resources)
		test.RequireNodeUsage(t, pool, a.NodeID, a.Resources)
	})

	t.Run("does not overwrite existing allocation", func(t *testing.T) {
		test.CleanTables(t, pool)

		a := test.InsertAllocation(t, pool)

		require.NoError(t, repo.CreateAllocation(ctx, a))

		expected := test.GetAllocation(t, pool, a.ID)

		duplicate := a
		duplicate.Resources = resource.Resources{
			CPU: 1, RAM: 20, Disk: 300,
		}
		duplicate.ExpiresAt = a.ExpiresAt.Add(time.Hour)

		err := repo.CreateAllocation(ctx, duplicate)

		require.Error(t, err)
		require.Equal(t, expected, test.GetAllocation(t, pool, a.ID))
	})

	t.Run("rejects missing references", func(t *testing.T) {
		tests := []struct {
			name   string
			mutate func(*allocation.Allocation)
		}{
			{
				name: "tenant not found",
				mutate: func(a *allocation.Allocation) {
					a.TenantID = uuid.New()
				},
			},
			{
				name: "node not found",
				mutate: func(a *allocation.Allocation) {
					a.NodeID = uuid.New()
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				test.CleanTables(t, pool)

				a := test.InsertAllocation(t, pool)
				tt.mutate(&a)

				err := repo.CreateAllocation(ctx, a)

				require.Error(t, err)
				test.RequireAllocationNotExists(t, pool, a.ID)
			})
		}
	})
}
