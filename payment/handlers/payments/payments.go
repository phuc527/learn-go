package payments

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrder(&order)); err != nil {
		return web.Fail(err)
	}

	if order.Status != models.OrderPending {
		var invalid validation.Errors
		invalid.Add("order", "This order is not payable.")
		return web.InvalidErrors(invalid)
	}

	// ponytail: no row lock yet, two concurrent requests can both pay; N4 fixes it with FOR UPDATE.
	err = db.Transaction(r, func(ctx context.Context) error {
		payment := models.Payment{
			OrderID:  order.ID,
			Amount:   order.Amount,
			Currency: order.Currency,
			Status:   models.PaymentSucceeded,
			Provider: "fake",
		}
		if err := model.Create(ctx, &payment); err != nil {
			return err
		}

		return model.Update(ctx, &order, db.Values{"status": models.OrderPaid})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", "order", order.ID)
}
