package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOwnersSeeTheirOrderWithPayments(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	order := client.Create(factories.Order.For("user", me))
	payment := client.Create(factories.Payment.For("order", order))

	client.ActingAs(&me).
		Get(fmt.Sprintf("/orders/%d", order.ID)).
		AssertOK().
		AssertInertia("Orders/Show").
		AssertProp("order.id", order.ID).
		AssertProp("payments.0.id", payment.ID)
}

func TestSomeoneElsesOrderIsNotFound(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	theirs := client.Create(factories.Order)

	client.ActingAs(&me).Get(fmt.Sprintf("/orders/%d", theirs.ID)).AssertStatus(http.StatusNotFound)
	client.ActingAs(&me).Post(fmt.Sprintf("/orders/%d/payments", theirs.ID), nil).AssertStatus(http.StatusNotFound)

	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseHas("orders", db.Values{"id": theirs.ID, "status": "pending"})
}

func TestPayingAPendingOrder(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	order := client.Create(factories.Order.For("user", me), func(o *models.Order) {
		o.Amount = 1250
		o.Currency = "USD"
	})

	client.ActingAs(&me).
		Post(fmt.Sprintf("/orders/%d/payments", order.ID), nil).
		AssertRedirect(fmt.Sprintf("/orders/%d", order.ID))

	client.AssertDatabaseCount("payments", 1)
	client.AssertDatabaseHas("payments", db.Values{
		"order_id": order.ID,
		"amount":   1250,
		"currency": "USD",
		"status":   "succeeded",
	})
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "paid"})
}

func TestAPaidOrderCannotBePaidAgain(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	order := client.Create(factories.Order.For("user", me), func(o *models.Order) {
		o.Status = models.OrderPaid
	})

	client.ActingAs(&me).
		Post(fmt.Sprintf("/orders/%d/payments", order.ID), nil).
		AssertInvalid("order")

	client.AssertDatabaseCount("payments", 0)
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "paid"})
}

func TestTheDatabaseRejectsInvalidPayments(t *testing.T) {
	cases := map[string]string{
		"zero amount":        "insert into payments (order_id, amount, currency, provider) values (?, 0, 'VND', 'fake')",
		"lowercase currency": "insert into payments (order_id, amount, currency, provider) values (?, 100, 'vnd', 'fake')",
		"unknown status":     "insert into payments (order_id, amount, currency, provider, status) values (?, 100, 'VND', 'fake', 'refunded')",
	}

	for name, query := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			order := client.Create(factories.Order)

			_, err := db.Exec(client.Context(), query, order.ID)

			if db.FailureOf(err) != db.CheckViolation {
				t.Fatalf("want check violation, got %v", err)
			}
		})
	}
}

func TestTheDatabaseAllowsOnlyOneSucceededPaymentPerOrder(t *testing.T) {
	client := tests.New(t)
	order := client.Create(factories.Order)
	insert := "insert into payments (order_id, amount, currency, provider, status) values (?, 100, 'VND', 'fake', ?)"

	succeeded, failed := string(models.PaymentSucceeded), string(models.PaymentFailed)

	for _, status := range []string{failed, succeeded, failed} {
		if _, err := db.Exec(client.Context(), insert, order.ID, status); err != nil {
			t.Fatalf("%s payment: %v", status, err)
		}
	}

	// A savepoint keeps the test's own transaction usable after the expected failure...
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		_, err := db.Exec(ctx, insert, order.ID, succeeded)
		return err
	})
	if !db.IsUniqueViolation(err) {
		t.Fatalf("want unique violation, got %v", err)
	}
}
