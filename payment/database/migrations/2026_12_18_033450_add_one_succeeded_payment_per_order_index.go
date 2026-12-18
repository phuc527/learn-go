package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Last line of defence against double charging: even a code path that forgets the row lock can't commit a second success...
func addOneSucceededPaymentPerOrderIndex(ctx context.Context) error {
	_, err := db.Exec(ctx, "create unique index payments_one_succeeded_per_order on payments (order_id) where status = 'succeeded'")

	return err
}
