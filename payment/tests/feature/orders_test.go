package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/orders").AssertRedirect("/login")
}

func TestUsersSeeOnlyTheirOwnOrders(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	mine := client.Create(factories.Order.For("user", me))
	client.Create(factories.Order)

	client.ActingAs(&me).
		Get("/orders").
		AssertOK().
		AssertInertia("Orders/Index").
		AssertPropMissing("orders.1").
		AssertProp("orders.0.id", mine.ID)
}

func TestAnOrderIsStoredInMinorUnits(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/orders", url.Values{"amount": {"12.50"}, "currency": {"USD"}}).
		AssertRedirect("/orders")

	client.AssertDatabaseHas("orders", db.Values{
		"user_id":  user.ID,
		"amount":   1250,
		"currency": "USD",
		"status":   "pending",
	})
}

func TestInvalidOrdersAreRejected(t *testing.T) {
	cases := map[string]struct {
		amount, currency, field string
	}{
		"zero":             {"0", "VND", "amount"},
		"negative":         {"-5", "VND", "amount"},
		"half a dong":      {"1000.5", "VND", "amount"},
		"fraction of cent": {"12.505", "USD", "amount"},
		"not a number":     {"abc", "VND", "amount"},
		"unknown currency": {"10", "EUR", "currency"},
		"too large":        {"99999999999999999999", "VND", "amount"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)

			client.ActingAs(&user).
				Post("/orders", url.Values{"amount": {tc.amount}, "currency": {tc.currency}}).
				AssertInvalid(tc.field)

			client.AssertDatabaseCount("orders", 0)
		})
	}
}

func TestAnUnknownCurrencyOnlyFlagsTheCurrency(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/orders", url.Values{"amount": {"10"}, "currency": {"EUR"}}).
		AssertInvalid("currency").
		AssertValid("amount")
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
