package allocation

import (
	"cloud-allocator/internal/domain/resource"
	"cloud-allocator/pkg/status"
	"testing"
	"time"
	"uuid"

	"github.com/go-openapi/testify/assert"
	"github.com/go-openapi/testify/require"
)

func TestNewAllocation(t *testing.T) {
	resources, _ := resource.NewResources(1, 2, 3)
	id1 := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	id2 := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	allocation, err := NewAllocation(id1, id2, resources, 5*time.Second)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil(), allocation.ID)
	assert.Equal(t, id1, allocation.TenantID)
	assert.Equal(t, id2, allocation.NodeID)
	assert.Equal(t, StatusReserved, allocation.Status)
	assert.Equal(t, resources.CPU, allocation.Resources.CPU)
	assert.Equal(t, resources.RAM, allocation.Resources.RAM)
	assert.Equal(t, resources.Disk, allocation.Resources.Disk)
}

func TestNewAllocation_Invariants(t *testing.T) {
	t.Run("empty allocation", func(t *testing.T) {
		_, err := NewAllocation(uuid.Nil(), uuid.Nil(), resource.Resources{
			CPU:  0,
			RAM:  0,
			Disk: 0,
		}, 1)
		assert.ErrorIs(t, err, resource.ErrorEmptyResources)
	})

	t.Run("not empty allocation", func(t *testing.T) {
		_, err := NewAllocation(uuid.Nil(), uuid.Nil(), resource.Resources{
			CPU:  1,
			RAM:  0,
			Disk: 0,
		}, 1)
		assert.NoError(t, err)
	})

	t.Run("expiration in the past", func(t *testing.T) {
		_, err := NewAllocation(uuid.Nil(), uuid.Nil(), resource.Resources{
			CPU:  1,
			RAM:  0,
			Disk: 0,
		}, -1)
		assert.ErrorIs(t, err, ErrorNegativeExpiration)
	})
}

func TestChangeStatus_Transitions(t *testing.T) {
	tests := []struct {
		name     string
		from, to Status
		err      error
	}{
		{"valid transition", StatusReserved, StatusAllocated, nil},
		{"valid transition", StatusReserved, StatusCancelled, nil},
		{"valid transition", StatusReserved, StatusExpired, nil},
		{"valid transition", StatusAllocated, StatusReleased, nil},
		{"invalid transition", StatusReserved, StatusReleased, status.ErrorInvalidTransition},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			allocation := Allocation{Status: tc.from}
			err := allocation.ChangeStatus(tc.to)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}
