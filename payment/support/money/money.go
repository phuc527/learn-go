// Package money converts between what people type ("12.50 USD") and what the
// database stores: whole minor units (1250 cents).
package money

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.laravel.com/numeric"
)

type currency struct {
	code        string
	minorDigits int
}

// Ordered, so forms list currencies the same way every time...
var supported = []currency{
	{code: "VND", minorDigits: 0},
	{code: "USD", minorDigits: 2},
}

var (
	ErrUnknownCurrency = errors.New("unknown currency")
	ErrTooPrecise      = errors.New("too many decimal places for currency")
	ErrOutOfRange      = errors.New("amount out of range")
)

func Currencies() []string {
	codes := make([]string, len(supported))
	for i, c := range supported {
		codes[i] = c.code
	}

	return codes
}

// ToMinor turns 12.50 USD into 1250. It refuses 12.505 USD rather than rounding,
// because silently rounding money is how cents go missing...
func ToMinor(amount numeric.Decimal, code string) (int64, error) {
	i := slices.IndexFunc(supported, func(c currency) bool { return c.code == code })
	if i < 0 {
		return 0, fmt.Errorf("%w: %q", ErrUnknownCurrency, code)
	}
	digits := supported[i].minorDigits

	if !amount.Round(digits).Equal(amount) {
		return 0, fmt.Errorf("%w: %s %s", ErrTooPrecise, amount, code)
	}

	scale := numeric.FromInt(pow10(digits))
	minor, err := strconv.ParseInt(amount.Mul(scale).Round(0).String(), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %s %s", ErrOutOfRange, amount, code)
	}

	return minor, nil
}

func pow10(n int) int64 {
	p := int64(1)
	for range n {
		p *= 10
	}

	return p
}
