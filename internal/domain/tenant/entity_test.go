package tenant

import (
	"cloud-allocator/internal/domain/resource"
	"testing"
	"uuid"

	"github.com/go-openapi/testify/assert"
	"github.com/go-openapi/testify/require"
)

func TestNewTenant(t *testing.T) {
	quota, _ := resource.NewResources(1, 2, 3)
	used, _ := resource.NewResources(1, 2, 3)
	tenant, err := NewTenant("test", quota, used)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil(), tenant.ID)
	assert.Equal(t, "test", tenant.Name)
	assert.Equal(t, quota.CPU, tenant.Quota.CPU)
	assert.Equal(t, quota.RAM, tenant.Quota.RAM)
	assert.Equal(t, quota.Disk, tenant.Quota.Disk)
	assert.Equal(t, used.CPU, tenant.Used.CPU)
	assert.Equal(t, used.RAM, tenant.Used.RAM)
	assert.Equal(t, used.Disk, tenant.Used.Disk)
}

func TestNewTenant_Invariants(t *testing.T) {
	tests := []struct {
		name                                                      string
		quotaCPU, quotaRAM, quotaDisk, usedCPU, usedRAM, usedDisk int
		err                                                       error
	}{
		{
			"no error if used does not exceed quota",
			0, 0, 0, 0, 0, 0,
			nil,
		},
		{
			"error if used cpu exceeds quota",
			0, 0, 0, 1, 0, 0,
			resource.ErrorExceedingResources,
		},
		{
			"error if used ram exceeds quota",
			0, 0, 0, 0, 1, 0,
			resource.ErrorExceedingResources,
		},
		{
			"error if used disk exceeds quota",
			0, 0, 0, 0, 0, 1,
			resource.ErrorExceedingResources,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			quota, err := resource.NewResources(tc.quotaCPU, tc.quotaRAM, tc.quotaDisk)
			require.NoError(t, err)

			used, err := resource.NewResources(tc.usedCPU, tc.usedRAM, tc.usedDisk)
			require.NoError(t, err)

			_, err = NewTenant("test", quota, used)
			require.ErrorIs(t, err, tc.err)
		})
	}
}
