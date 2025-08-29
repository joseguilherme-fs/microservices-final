package domain

import "time"

type OrderItem struct {
	ProductCode string `json:"product_code"`
	Quantity    int32  `json:"quantity"`
}

type Shipping struct {
	ID           int64       `json:"id"`
	OrderID      int64       `json:"order_id"`
	Status       string      `json:"status"`
	Items        []OrderItem `json:"order_items"`
	DeliveryDate int64       `json:"delivery_date"`
}

func (s *Shipping) CalculateDelivery() {
	totalItems := 0
	for _, item := range s.Items {
		totalItems += int(item.Quantity)
	}

	// Prazo mínimo de 1 dia
	deliveryDays := 1
	// A cada 5 unidades, adiciona um dia
	deliveryDays += totalItems / 5

	s.DeliveryDate = time.Now().AddDate(0, 0, deliveryDays).Unix()
}

func NewShipping(orderId int64, items []OrderItem) Shipping {
	shipping := Shipping{
		OrderID: orderId,
		Status:  "Pending",
		Items:   items,
	}
	shipping.CalculateDelivery()
	return shipping
}