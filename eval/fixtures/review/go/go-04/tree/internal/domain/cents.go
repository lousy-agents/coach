package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// Cents is an amount of money in hundredths. It is never negative.
type Cents int64

// amountBits limits one amount to about 42 million, so that sums cannot overflow.
const amountBits = 32

// ParseCents reads an amount such as 18.40, always with two decimals.
func ParseCents(text string) (Cents, error) {
	whole, fraction, found := strings.Cut(text, ".")
	if !found || len(fraction) != 2 || whole == "" {
		return 0, fmt.Errorf("%q is not an amount such as 18.40", text)
	}
	value, err := strconv.ParseUint(whole+fraction, 10, amountBits)
	if err != nil {
		return 0, fmt.Errorf("%q is too large or not an amount such as 18.40", text)
	}
	return Cents(value), nil
}

func (c Cents) String() string {
	return fmt.Sprintf("%d.%02d", c/100, c%100)
}
