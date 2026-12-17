package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type OrderStatus string

const (
	OrderPending   OrderStatus = "pending"
	OrderPaid      OrderStatus = "paid"
	OrderCancelled OrderStatus = "cancelled"
	OrderExpired   OrderStatus = "expired"
)

// Amount is in the currency's minor unit (VND has none, USD uses cents), never a float...
type Order struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Amount    int64       `json:"amount"`
	Currency  string      `json:"currency"`
	Status    OrderStatus `json:"status" db:",default"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Payments []Payment `json:"payments,omitzero" model:"has_many"`
}

// Someone else's order answers 404 so its existence doesn't leak...
func ViewOrder(order *Order) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != order.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
