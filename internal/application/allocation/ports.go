package allocation

import (
	"cloud-allocator/internal/application/transaction"
	"cloud-allocator/internal/domain/allocation"
	"cloud-allocator/internal/domain/node"
	"cloud-allocator/internal/domain/tenant"
)

type ServiceProvider struct {
	TenantRepo     tenant.Repository
	NodeRepo       node.Repository
	AllocationRepo allocation.Repository
}

type UseCase struct {
	txManager transaction.Manager[*ServiceProvider]
}

func NewUseCase(txManager transaction.Manager[*ServiceProvider]) *UseCase {
	return &UseCase{txManager: txManager}
}
