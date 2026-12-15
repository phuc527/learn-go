package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheOrderListRenders(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(3, factories.Order)

	client.Get("/orders").AssertOK().AssertInertia("Orders/Index")
}

func TestTheDatabaseRejectsInvalidOrders(t *testing.T) {
	cases := map[string]string{
		"zero amount":        "insert into orders (user_id, amount, currency) values (?, 0, 'VND')",
		"negative amount":    "insert into orders (user_id, amount, currency) values (?, -100, 'VND')",
		"lowercase currency": "insert into orders (user_id, amount, currency) values (?, 100, 'vnd')",
		"unknown status":     "insert into orders (user_id, amount, currency, status) values (?, 100, 'VND', 'refunded')",
	}

	for name, query := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			owner := client.Create(factories.User)

			_, err := db.Exec(client.Context(), query, owner.ID)

			if db.FailureOf(err) != db.CheckViolation {
				t.Fatalf("want check violation, got %v", err)
			}
		})
	}
}
