package api

import (
	"log"

	"github.com/joseguilherme-fs/microservices/order/internal/application/core/domain"
	"github.com/joseguilherme-fs/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db       ports.DBPort
	payment  ports.PaymentPort
	shipping ports.ShippingPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort, shipping ports.ShippingPort) *Application {
	return &Application{
		db:       db,
		payment:  payment,
		shipping: shipping,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	// Validação: máximo 50 itens no total
	totalItems := 0
	for _, item := range order.OrderItems {
		totalItems += item.Quantity
	}
	if totalItems > 50 {
		return domain.Order{}, status.Errorf(
			codes.InvalidArgument,
			"Order has %d items in total, which exceeds the maximum allowed of 50.",
			totalItems,
		)
	}

	// Validação de itens
	for _, item := range order.OrderItems {
		exists, err := a.db.CheckProductExists(item.ProductCode)
		if err != nil {
			return domain.Order{}, status.Errorf(codes.Internal, "failed to check product existence: %v", err)
		}
		if !exists {
			return domain.Order{}, status.Errorf(codes.NotFound, "product with code '%s' not found", item.ProductCode)
		}
	}

	// Salva o pedido no banco
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}

	// Chama o serviço de pagamento
	paymentErr := a.payment.Charge(&order)
	if paymentErr != nil {
		if status.Code(paymentErr) == codes.DeadlineExceeded {
			log.Println("Payment service timeout: deadline exceeded while processing order")
		}
		return domain.Order{}, paymentErr
	}

	// Chama o serviço de shipping
	shippingErr := a.shipping.Ship(&order)
	if shippingErr != nil {
		return domain.Order{}, shippingErr
	}

	return order, nil
}
