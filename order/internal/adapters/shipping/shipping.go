package shipping

import (
	"context"
	"time"

	"github.com/joseguilherme-fs/microservices-proto/golang/shipping"
	"github.com/joseguilherme-fs/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Adapter struct {
	shipping shipping.ShippingClient
}

func NewAdapter(shippingServiceUrl string) (*Adapter, error) {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	conn, err := grpc.Dial(shippingServiceUrl, opts...)
	if err != nil {
		return nil, err
	}

	client := shipping.NewShippingClient(conn)
	return &Adapter{shipping: client}, nil
}

func (a *Adapter) Ship(order *domain.Order) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var orderItems []*shipping.OrderItem
	for _, item := range order.OrderItems {
		orderItems = append(orderItems, &shipping.OrderItem{
			ProductCode: item.ProductCode,
			Quantity:    item.Quantity,
		})
	}

	_, err := a.shipping.Create(ctx, &shipping.CreateShippingRequest{
		OrderId:    order.ID,
		OrderItems: orderItems,
	})

	return err
}