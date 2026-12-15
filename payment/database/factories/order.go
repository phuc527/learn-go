package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Order = factory.New(func(fake *factory.Faker) models.Order {
	return models.Order{
		Amount:   int64(fake.Number(10, 5000)) * 1000,
		Currency: "VND",
	}
}).For("user", User)
