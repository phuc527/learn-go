package money_test

import (
	"errors"
	"testing"

	"go.laravel.com/numeric"

	"app/support/money"
)

func TestToMinor(t *testing.T) {
	tests := []struct {
		amount   string
		currency string
		want     int64
		wantErr  error
	}{
		{"125000", "VND", 125000, nil},
		{"12.50", "USD", 1250, nil},
		{"12.5", "USD", 1250, nil},
		{"0.1", "USD", 10, nil},
		{"12", "USD", 1200, nil},
		{"12.505", "USD", 0, money.ErrTooPrecise},
		{"1000.5", "VND", 0, money.ErrTooPrecise},
		{"10", "EUR", 0, money.ErrUnknownCurrency},
		{"99999999999999999999", "VND", 0, money.ErrOutOfRange},
	}

	for _, tt := range tests {
		t.Run(tt.amount+" "+tt.currency, func(t *testing.T) {
			got, err := money.ToMinor(numeric.MustParse(tt.amount), tt.currency)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
