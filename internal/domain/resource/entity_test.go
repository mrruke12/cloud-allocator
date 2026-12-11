package resource

import (
	"testing"

	"github.com/go-openapi/testify/require"
	"github.com/stretchr/testify/assert"
)

func TestNewResource_Invariants(t *testing.T) {
	tests := []struct {
		name           string
		cpu, ram, disk int
		err            error
	}{
		{"all resources are positive", 0, 0, 0, nil},
		{"all resources are positive", 1, 0, 0, nil},
		{"all resources are positive", 0, 1, 0, nil},
		{"all resources are positive", 0, 0, 1, nil},
		{"all resources are positive", 100, 100, 100, nil},
		{"cpu is negative", -1, 0, 0, ErrorNegativeResources},
		{"ram is negative", 0, -1, 0, ErrorNegativeResources},
		{"disk is negative", 0, 0, -1, ErrorNegativeResources},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewResources(tc.cpu, tc.ram, tc.disk)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}

func TestNewResource(t *testing.T) {
	r, err := NewResources(1, 2, 3)
	require.NoError(t, err)
	assert.Equal(t, 1, r.CPU)
	assert.Equal(t, 2, r.RAM)
	assert.Equal(t, 3, r.Disk)
}
