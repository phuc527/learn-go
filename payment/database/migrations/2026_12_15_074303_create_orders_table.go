package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount")
		table.Char("currency").Length(3)
		table.String("status").Length(20).Default("pending")
		table.Timestamps()

		table.Index("user_id", "created_at")

		table.Check("orders_amount_positive", "amount > 0")
		table.Check("orders_currency_upper", "currency = upper(currency)")
		table.Check("orders_status_valid", "status in ('pending', 'paid', 'cancelled', 'expired')")
	})
}
