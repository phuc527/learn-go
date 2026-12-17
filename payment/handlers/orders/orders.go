package orders

import (
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/money"
)

type NewOrder struct {
	Amount   numeric.Decimal `json:"amount"`
	Currency string          `json:"currency"`
}

func (f *NewOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Currency, rule.Required, rule.In(money.Currencies()...)),
		rule.Field(&f.Amount, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if f.Amount.Sign() <= 0 {
				return field.Fail("The :attribute must be greater than zero.")
			}

			_, err := money.ToMinor(f.Amount, f.Currency)
			switch {
			case errors.Is(err, money.ErrTooPrecise):
				return field.Fail("The :attribute has too many decimal places for the currency.")
			case errors.Is(err, money.ErrOutOfRange):
				return field.Fail("The :attribute is too large.")
			}

			return nil
		})),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	orders, err := model.Query[models.Order]().
		WhereEq("user_id", user.ID).
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Index", inertia.Props{
		"orders":     orders,
		"currencies": money.Currencies(),
	})
}

func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewOrder(&order)); err != nil {
		return web.Fail(err)
	}

	payments, err := model.Related[models.Payment](&order, "payments").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{
		"order":    order,
		"payments": payments,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewOrder]()
	if err != nil {
		return web.Fail(err)
	}

	amount, err := money.ToMinor(form.Amount, form.Currency)
	if err != nil {
		return web.Fail(err)
	}

	order := models.Order{
		UserID:   models.CurrentUser(r).ID,
		Amount:   amount,
		Currency: form.Currency,
	}
	if err := model.Create(r, &order); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.index")
}
