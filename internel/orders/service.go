package orders

import (
    "fmt"
)

type OrderService struct {
    writer   RepositoryWriter
    notifier Notifier
}

func NewOrderServis(writer RepositoryWriter, notifier Notifier) *OrderService {
    return &OrderService{
        writer,
        notifier}
}

func (s *OrderService) CreateOrder(customer string, products []string, total float64) error {
    order := Order{
        Customer: customer,
        Products: products,
        Total:    total,
        Status:   "pending",
    }

    if err := s.writer.Create(order); err != nil {
        return err
    }

    msg := fmt.Sprintf("Заказ создан. Клиент %s, сумма : %.2f, товаров %d",
        customer, total, len(products),
    )
    if err := s.notifier.Send(customer, msg); err != nil {
        return err
    }

    return nil
}
