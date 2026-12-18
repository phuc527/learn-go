package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_15_074303_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_17_030415_create_payments_table", Run: createPaymentsTable},
	{Name: "2026_12_18_033450_add_one_succeeded_payment_per_order_index", Run: addOneSucceededPaymentPerOrderIndex},
}
