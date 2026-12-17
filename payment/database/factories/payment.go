package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Payment = factory.New(func(fake *factory.Faker) models.Payment {
	return models.Payment{
		Amount:   int64(fake.Number(10, 5000)) * 1000,
		Currency: "VND",
		Status:   models.PaymentSucceeded,
		Provider: "fake",
	}
}).For("order", Order)
