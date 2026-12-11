package node

import (
	"cloud-allocator/internal/domain/resource"
	"cloud-allocator/pkg/status"
	"testing"
	"uuid"

	"github.com/go-openapi/testify/assert"
	"github.com/go-openapi/testify/require"
)

func TestNewNode(t *testing.T) {
	capacity, _ := resource.NewResources(1, 2, 3)
	used, _ := resource.NewResources(1, 2, 3)
	node, err := NewNode("test", capacity, used)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil(), node.ID)
	assert.Equal(t, "test", node.Name)
	assert.Equal(t, StatusActive, node.Status)
	assert.Equal(t, capacity.CPU, node.Capacity.CPU)
	assert.Equal(t, capacity.RAM, node.Capacity.RAM)
	assert.Equal(t, capacity.Disk, node.Capacity.Disk)
	assert.Equal(t, used.CPU, node.Used.CPU)
	assert.Equal(t, used.RAM, node.Used.RAM)
	assert.Equal(t, used.Disk, node.Used.Disk)
}

func TestNewNode_Invariants(t *testing.T) {
	tests := []struct {
		name                                                               string
		capacityCPU, capacityRAM, capacityDisk, usedCPU, usedRAM, usedDisk int
		err                                                                error
	}{
		{
			"no error if used does not exceed capacity",
			0, 0, 0, 0, 0, 0,
			nil,
		},
		{
			"error if used cpu exceeds capacity",
			0, 0, 0, 1, 0, 0,
			resource.ErrorExceedingResources,
		},
		{
			"error if used ram exceeds capacity",
			0, 0, 0, 0, 1, 0,
			resource.ErrorExceedingResources,
		},
		{
			"error if used disk exceeds capacity",
			0, 0, 0, 0, 0, 1,
			resource.ErrorExceedingResources,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			capacity, err := resource.NewResources(tc.capacityCPU, tc.capacityRAM, tc.capacityDisk)
			require.NoError(t, err)

			used, err := resource.NewResources(tc.usedCPU, tc.usedRAM, tc.usedDisk)
			require.NoError(t, err)

			_, err = NewNode("test", capacity, used)
			require.ErrorIs(t, err, tc.err)
		})
	}
}

func TestChangeStatus_Transitions(t *testing.T) {
	tests := []struct {
		name     string
		from, to Status
		err      error
	}{
		{"valid transition", StatusActive, StatusMaintenance, nil},
		{"valid transition", StatusMaintenance, StatusActive, nil},
		{"invalid transition", StatusActive, StatusActive, status.ErrorInvalidTransition},
		{"invalid transition", StatusMaintenance, StatusMaintenance, status.ErrorInvalidTransition},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := Node{Status: tc.from}
			err := node.ChangeStatus(tc.to)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}
