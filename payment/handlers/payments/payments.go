package payments

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

var errNotPayable = errors.New("order is not payable")

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrder(&order)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		// The status read before the lock may be stale; a concurrent pay could have committed since...
		order, err := model.Query[models.Order]().WhereEq("id", order.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if order.Status != models.OrderPending {
			return errNotPayable
		}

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
	if errors.Is(err, errNotPayable) || db.IsUniqueViolation(err) {
		var invalid validation.Errors
		invalid.Add("order", "This order is not payable.")
		return web.InvalidErrors(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", "order", order.ID)
}
