package ports

import (
	"context"
	"github.com/joseguilherme-fs/microservices/shipping/internal/application/core/domain"
)

type APIPort interface {
	Create(ctx context.Context, shipping domain.Shipping) (domain.Shipping, error)
}