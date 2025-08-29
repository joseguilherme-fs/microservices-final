package ports

import (
	"context"
	"github.com/joseguilherme-fs/microservices/shipping/internal/application/core/domain"
)

type DBPort interface {
	Save(ctx context.Context, shipping *domain.Shipping) error
}