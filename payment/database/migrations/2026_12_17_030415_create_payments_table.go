package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.BigInteger("amount")
		table.Char("currency").Length(3)
		table.String("status").Length(20).Default("pending")
		table.String("provider").Length(30)
		table.String("provider_ref").Length(100).Nullable()
		table.Timestamps()

		table.Index("order_id", "created_at")

		table.Check("payments_amount_positive", "amount > 0")
		table.Check("payments_currency_upper", "currency = upper(currency)")
		table.Check("payments_status_valid", "status in ('pending', 'succeeded', 'failed')")
	})
}
