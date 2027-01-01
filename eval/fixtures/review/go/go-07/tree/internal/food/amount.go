// Package food has recipes and the amounts of what goes into them.
package food

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Kind tells what an amount measures.
type Kind int

// The kinds of amounts, in grams, millilitres and pieces.
const (
	Weight Kind = iota
	Volume
	Pieces
)

const maxNumber = 100_000

// Amount is an amount of some food, in thousandths of its unit.
type Amount struct {
	Kind  Kind
	Milli int64
}

var units = map[string]Amount{
	"g":  {Weight, 1000},
	"kg": {Weight, 1000_000},
	"ml": {Volume, 1000},
	"l":  {Volume, 1000_000},
	"pc": {Pieces, 1000},
}

// ParseAmount reads a number and a unit, such as 2.5 and kg.
func ParseAmount(number, unit string) (Amount, error) {
	one, ok := units[strings.ToLower(unit)]
	if !ok {
		return Amount{}, fmt.Errorf("%q is not one of the units g, kg, ml, l and pc", unit)
	}
	n, err := strconv.ParseFloat(number, 64)
	if err != nil || !(n > 0 && n <= maxNumber) {
		return Amount{}, fmt.Errorf("%q is not an amount", number)
	}
	a := Amount{Kind: one.Kind, Milli: int64(math.Round(n * float64(one.Milli)))}
	if a.Milli == 0 {
		return Amount{}, fmt.Errorf("%s %s is too little to measure", number, unit)
	}
	return a, nil
}

// Scale returns the amount for some portions of a recipe that serves others,
// rounded up.
func (a Amount) Scale(portions, serves int64) Amount {
	a.Milli = (a.Milli*portions + serves - 1) / serves
	return a
}

// String writes the amount in full grams, millilitres or pieces, rounded up. From
// 1000 on it uses kilograms and litres.
func (a Amount) String() string {
	n := (a.Milli + 999) / 1000
	small, large := "g", "kg"
	switch a.Kind {
	case Volume:
		small, large = "ml", "l"
	case Pieces:
		return fmt.Sprintf("%d pc", n)
	}
	if n < 1000 {
		return fmt.Sprintf("%d %s", n, small)
	}
	return strconv.FormatFloat(float64(n)/1000, 'f', -1, 64) + " " + large
}
