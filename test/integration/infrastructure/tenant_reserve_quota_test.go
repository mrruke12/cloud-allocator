//go:build integration

package infrastructure

import (
	"cloud-allocator/internal/domain/resource"
	"cloud-allocator/internal/domain/tenant"
	"cloud-allocator/internal/infrastructure/postgres"
	"cloud-allocator/test"
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

func TestReserveQuota(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	repo := postgres.NewTenantRepository(pool)

	t.Run("increments existing usage", func(t *testing.T) {
		test.CleanTables(t, pool)

		tenantID := test.InsertTenant(t, pool,
			resource.Resources{CPU: 10, RAM: 100, Disk: 1000},
			resource.Resources{CPU: 2, RAM: 20, Disk: 200},
		)

		err := repo.ReserveQuota(ctx, tenantID,
			resource.Resources{CPU: 3, RAM: 30, Disk: 300},
		)

		require.NoError(t, err)
		test.RequireTenantUsage(t, pool, tenantID,
			resource.Resources{CPU: 5, RAM: 50, Disk: 500},
		)
	})

	t.Run("allows reaching exact quota", func(t *testing.T) {
		test.CleanTables(t, pool)

		quota := resource.Resources{
			CPU: 10, RAM: 100, Disk: 1000,
		}

		tenantID := test.InsertTenant(t, pool, quota,
			resource.Resources{CPU: 7, RAM: 70, Disk: 700},
		)

		err := repo.ReserveQuota(ctx, tenantID,
			resource.Resources{CPU: 3, RAM: 30, Disk: 300},
		)

		require.NoError(t, err)
		test.RequireTenantUsage(t, pool, tenantID, quota)
	})

	t.Run("rejects quota exceeded atomically", func(t *testing.T) {
		tests := []struct {
			name      string
			resources resource.Resources
		}{
			{
				name: "cpu",
				resources: resource.Resources{
					CPU: 6, RAM: 10, Disk: 100,
				},
			},
			{
				name: "ram",
				resources: resource.Resources{
					CPU: 1, RAM: 51, Disk: 100,
				},
			},
			{
				name: "disk",
				resources: resource.Resources{
					CPU: 1, RAM: 10, Disk: 501,
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				test.CleanTables(t, pool)

				quota := resource.Resources{
					CPU: 10, RAM: 100, Disk: 1000,
				}
				used := resource.Resources{
					CPU: 5, RAM: 50, Disk: 500,
				}

				tenantID := test.InsertTenant(t, pool, quota, used)

				err := repo.ReserveQuota(
					ctx, tenantID, tt.resources,
				)

				require.ErrorIs(t, err, tenant.ErrorQuotaExceeded)
				test.RequireTenantUsage(t, pool, tenantID, used)
			})
		}
	})

	t.Run("tenant not found", func(t *testing.T) {
		test.CleanTables(t, pool)

		err := repo.ReserveQuota(ctx, uuid.New(),
			resource.Resources{CPU: 1, RAM: 10, Disk: 100},
		)

		require.ErrorIs(t, err, tenant.ErrorNotFound)
	})

	t.Run("concurrent reservations respect quota", func(t *testing.T) {
		test.CleanTables(t, pool)

		const (
			capacity = 10
			workers  = 20
		)

		quota := resource.Resources{
			CPU:  capacity,
			RAM:  capacity * 10,
			Disk: capacity * 100,
		}

		tenantID := test.InsertTenant(t, pool, quota, resource.Resources{})

		resources := resource.Resources{
			CPU: 1, RAM: 10, Disk: 100,
		}

		start := make(chan struct{})
		results := make(chan error, workers)

		var wg sync.WaitGroup

		for i := 0; i < workers; i++ {
			wg.Add(1)

			go func() {
				defer wg.Done()

				<-start
				results <- repo.ReserveQuota(ctx, tenantID, resources)
			}()
		}

		close(start)
		wg.Wait()
		close(results)

		var succeeded, rejected int

		for err := range results {
			if err == nil {
				succeeded++
				continue
			}

			require.ErrorIs(t, err, tenant.ErrorQuotaExceeded)
			rejected++
		}

		require.Equal(t, capacity, succeeded)
		require.Equal(t, workers-capacity, rejected)
		test.RequireTenantUsage(t, pool, tenantID, quota)
	})
}
