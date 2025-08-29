package ports

import "github.com/joseguilherme-fs/microservices/order/internal/application/core/domain"

type ShippingPort interface {
	Ship(order *domain.Order) error
}