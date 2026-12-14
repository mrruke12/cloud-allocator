package postgres

import (
	"cloud-allocator/internal/domain/resource"
	"cloud-allocator/internal/domain/tenant"
	"context"
	"regexp"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
)

var quotaExceededRegexp = regexp.MustCompile("tenants_.+_quota_exceeded")

type TenantRepository struct {
	db Querier
}

func NewTenantRepository(db Querier) tenant.Repository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) ReserveQuota(ctx context.Context, tenantID uuid.UUID, resources resource.Resources) error {
	sql := `
		update tenants
		set 
			used_cpu = used_cpu + $1,
			used_ram = used_ram + $2,
			used_disk = used_disk + $3,
			updated_at = now()
		where id = $4
	`

	tag, err := r.db.Exec(ctx, sql, resources.CPU, resources.RAM, resources.Disk, tenantID)

	if err != nil {
		return handleAsPgErr(err, func(pgErr *pgconn.PgError) error {
			if pgErr.Code == "23514" {
				if quotaExceededRegexp.MatchString(pgErr.ConstraintName) {
					return tenant.ErrorQuotaExceeded
				}
			}

			return pgErr
		})
	}

	if tag.RowsAffected() == 0 {
		return tenant.ErrorNotFound
	}

	return nil
}
