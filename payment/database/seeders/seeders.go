package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	_, err = factories.Order.For("user", user).CreateMany(ctx, 5)
	if err == nil {
		_, err = factories.Order.For("user", user).Create(ctx, func(order *models.Order) {
			order.Amount = 1250
			order.Currency = "USD"
			order.Status = models.OrderPaid
		})
	}

	return err
}
