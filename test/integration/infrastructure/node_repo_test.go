//go:build integration

package infrastructure

import (
	"cloud-allocator/internal/domain/node"
	"cloud-allocator/internal/domain/resource"
	"cloud-allocator/internal/infrastructure/postgres"
	"cloud-allocator/test"
	"context"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
)

const schedulableNodeStatus = "ready"

func TestReserveResources(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewNodeRepository(pool)

	t.Run("increments existing usage", func(t *testing.T) {
		test.CleanTables(t, pool)

		nodeID := test.InsertNode(t, pool,
			resource.Resources{CPU: 10, RAM: 100, Disk: 1000},
			resource.Resources{CPU: 2, RAM: 20, Disk: 200},
		)

		id, err := repo.ReserveResources(ctx,
			resource.Resources{CPU: 3, RAM: 30, Disk: 300},
		)

		require.NoError(t, err)
		require.Equal(t, nodeID, id)
		test.RequireNodeUsage(t, pool, nodeID,
			resource.Resources{CPU: 5, RAM: 50, Disk: 500},
		)
	})

	t.Run("allows reaching exact capacity", func(t *testing.T) {
		test.CleanTables(t, pool)

		capacity := resource.Resources{
			CPU: 10, RAM: 100, Disk: 1000,
		}

		nodeID := test.InsertNode(t, pool, capacity,
			resource.Resources{CPU: 7, RAM: 70, Disk: 700},
		)

		id, err := repo.ReserveResources(ctx,
			resource.Resources{CPU: 3, RAM: 30, Disk: 300},
		)

		require.NoError(t, err)
		require.Equal(t, nodeID, id)
		test.RequireNodeUsage(t, pool, nodeID, capacity)
	})

	t.Run("skips nodes with insufficient resources", func(t *testing.T) {
		test.CleanTables(t, pool)

		capacity := resource.Resources{
			CPU: 10, RAM: 100, Disk: 1000,
		}

		insufficientUsages := []resource.Resources{
			{CPU: 9, RAM: 0, Disk: 0},
			{CPU: 0, RAM: 91, Disk: 0},
			{CPU: 0, RAM: 0, Disk: 901},
		}

		insufficientIDs := make([]uuid.UUID, 0, len(insufficientUsages))

		for _, used := range insufficientUsages {
			id := test.InsertNode(t, pool, capacity, used)
			insufficientIDs = append(insufficientIDs, id)
		}

		suitableID := test.InsertNode(t, pool, capacity,
			resource.Resources{CPU: 1, RAM: 10, Disk: 100},
		)

		id, err := repo.ReserveResources(ctx,
			resource.Resources{CPU: 2, RAM: 10, Disk: 100},
		)

		require.NoError(t, err)
		require.Equal(t, suitableID, id)

		test.RequireNodeUsage(t, pool, suitableID,
			resource.Resources{CPU: 3, RAM: 20, Disk: 200},
		)

		for i, nodeID := range insufficientIDs {
			test.RequireNodeUsage(t, pool, nodeID, insufficientUsages[i])
		}
	})

	t.Run("reserves resources on exactly one node", func(t *testing.T) {
		test.CleanTables(t, pool)

		capacity := resource.Resources{
			CPU: 10, RAM: 100, Disk: 1000,
		}
		used := resource.Resources{
			CPU: 1, RAM: 10, Disk: 100,
		}
		resources := resource.Resources{
			CPU: 2, RAM: 20, Disk: 200,
		}

		firstID := test.InsertNode(t, pool, capacity, used)
		secondID := test.InsertNode(t, pool, capacity, used)

		id, err := repo.ReserveResources(ctx, resources)

		require.NoError(t, err)
		require.Contains(t, []uuid.UUID{firstID, secondID}, id)

		for _, nodeID := range []uuid.UUID{firstID, secondID} {
			expected := used

			if nodeID == id {
				expected = resource.Resources{
					CPU: 3, RAM: 30, Disk: 300,
				}
			}

			test.RequireNodeUsage(t, pool, nodeID, expected)
		}
	})

	t.Run("no suitable nodes", func(t *testing.T) {
		t.Run("empty table", func(t *testing.T) {
			test.CleanTables(t, pool)

			_, err := repo.ReserveResources(ctx,
				resource.Resources{CPU: 1, RAM: 10, Disk: 100},
			)

			require.ErrorIs(t, err, node.ErrorNoSuitableNodes)
		})

		tests := []struct {
			name      string
			resources resource.Resources
		}{
			{
				name: "insufficient cpu",
				resources: resource.Resources{
					CPU: 6, RAM: 10, Disk: 100,
				},
			},
			{
				name: "insufficient ram",
				resources: resource.Resources{
					CPU: 1, RAM: 51, Disk: 100,
				},
			},
			{
				name: "insufficient disk",
				resources: resource.Resources{
					CPU: 1, RAM: 10, Disk: 501,
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				test.CleanTables(t, pool)

				capacity := resource.Resources{
					CPU: 10, RAM: 100, Disk: 1000,
				}
				used := resource.Resources{
					CPU: 5, RAM: 50, Disk: 500,
				}

				nodeID := test.InsertNode(t, pool, capacity, used)

				_, err := repo.ReserveResources(ctx, tt.resources)

				require.ErrorIs(t, err, node.ErrorNoSuitableNodes)
				test.RequireNodeUsage(t, pool, nodeID, used)
			})
		}
	})

	t.Run("skips locked node", func(t *testing.T) {
		test.CleanTables(t, pool)

		capacity := resource.Resources{
			CPU: 10, RAM: 100, Disk: 1000,
		}
		resources := resource.Resources{
			CPU: 1, RAM: 10, Disk: 100,
		}

		lockedID := test.InsertNode(t, pool, capacity, resource.Resources{})
		availableID := test.InsertNode(t, pool, capacity, resource.Resources{})

		test.LockNode(t, pool, lockedID)

		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()

		id, err := repo.ReserveResources(ctx, resources)

		require.NoError(t, err)
		require.Equal(t, availableID, id)

		test.RequireNodeUsage(t, pool, lockedID, resource.Resources{})
		test.RequireNodeUsage(t, pool, availableID, resources)
	})

	t.Run("does not wait when all suitable nodes are locked", func(t *testing.T) {
		test.CleanTables(t, pool)

		capacity := resource.Resources{
			CPU: 10, RAM: 100, Disk: 1000,
		}
		resources := resource.Resources{
			CPU: 1, RAM: 10, Disk: 100,
		}

		firstID := test.InsertNode(t, pool, capacity, resource.Resources{})
		secondID := test.InsertNode(t, pool, capacity, resource.Resources{})

		test.LockNode(t, pool, firstID, secondID)

		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()

		_, err := repo.ReserveResources(ctx, resources)

		require.ErrorIs(t, err, node.ErrorNoSuitableNodes)
		require.NoError(t, ctx.Err())

		test.RequireNodeUsage(t, pool, firstID, resource.Resources{})
		test.RequireNodeUsage(t, pool, secondID, resource.Resources{})
	})

	t.Run("concurrent reservations respect capacity", func(t *testing.T) {
		test.CleanTables(t, pool)

		const (
			capacity = 5
			workers  = 20
		)

		nodeCapacity := resource.Resources{
			CPU:  capacity,
			RAM:  capacity * 10,
			Disk: capacity * 100,
		}

		nodeID := test.InsertNode(t, pool, nodeCapacity, resource.Resources{})

		resources := resource.Resources{
			CPU: 1, RAM: 10, Disk: 100,
		}

		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		type result struct {
			id  uuid.UUID
			err error
		}

		start := make(chan struct{})
		results := make(chan result, workers)

		var wg sync.WaitGroup

		for i := 0; i < workers; i++ {
			wg.Add(1)

			go func() {
				defer wg.Done()

				<-start

				id, err := repo.ReserveResources(ctx, resources)

				results <- result{id: id, err: err}
			}()
		}

		close(start)
		wg.Wait()
		close(results)

		var succeeded int

		for res := range results {
			if res.err != nil {
				require.ErrorIs(t, res.err, node.ErrorNoSuitableNodes)
				continue
			}

			require.Equal(t, nodeID, res.id)
			succeeded++
		}

		require.Positive(t, succeeded)
		require.LessOrEqual(t, succeeded, capacity)

		test.RequireNodeUsage(t, pool, nodeID,
			resource.Resources{
				CPU:  succeeded,
				RAM:  succeeded * 10,
				Disk: succeeded * 100,
			},
		)

		for i := succeeded; i < capacity; i++ {
			id, err := repo.ReserveResources(ctx, resources)

			require.NoError(t, err)
			require.Equal(t, nodeID, id)
		}

		_, err := repo.ReserveResources(ctx, resources)

		require.ErrorIs(t, err, node.ErrorNoSuitableNodes)
		test.RequireNodeUsage(t, pool, nodeID, nodeCapacity)
	})
}
