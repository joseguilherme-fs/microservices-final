package grpc

import (
	"context"
	"fmt"
	"github.com/joseguilherme-fs/microservices-proto/golang/shipping"
	"github.com/joseguilherme-fs/microservices/shipping/internal/application/core/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (a Adapter) Create(ctx context.Context, request *shipping.CreateShippingRequest) (*shipping.CreateShippingResponse, error) {
	var orderItems []domain.OrderItem
	for _, item := range request.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: item.ProductCode,
			Quantity:    item.Quantity,
		})
	}

	newShipping := domain.NewShipping(request.OrderId, orderItems)
	result, err := a.api.Create(ctx, newShipping)
	if err != nil {
		return nil, status.New(codes.Internal, fmt.Sprintf("failed to create shipping entry: %v", err)).Err()
	}

	return &shipping.CreateShippingResponse{DeliveryDate: result.DeliveryDate}, nil
}