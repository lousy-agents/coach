package folder

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"example.com/ledgerline/internal/domain"
)

const maxQuantity = 10_000

// parseInvoice reads "field: value" lines. It goes on after a bad line and
// returns one problem for each of them.
func parseInvoice(file, text string) (domain.Invoice, []domain.Problem) {
	invoice := domain.Invoice{File: file}
	var problems []domain.Problem
	number := 0
	for line := range strings.Lines(text) {
		number++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		next, err := withLine(invoice, number, line)
		if err != nil {
			next.Damaged = true
			problems = append(problems, domain.Problem{
				Severity: domain.SeverityError,
				File:     file,
				Line:     number,
				Rule:     "syntax",
				Message:  err.Error(),
			})
		}
		invoice = next
	}
	return invoice, problems
}

// withLine returns the invoice with one more line. If the value is wrong, the
// field still counts as present.
func withLine(invoice domain.Invoice, number int, line string) (domain.Invoice, error) {
	field, value, found := strings.Cut(line, ":")
	if !found {
		return invoice, errors.New("the line is not of the form \"field: value\"")
	}
	field, value = strings.TrimSpace(field), strings.TrimSpace(value)
	if value == "" {
		return invoice, fmt.Errorf("the field %q has no value", field)
	}
	var err error
	switch field {
	case "number":
		err = once(field, invoice.Number.Line)
		invoice.Number = domain.Entry{Line: number, Value: value}
	case "customer":
		err = once(field, invoice.Customer.Line)
		invoice.Customer = domain.Entry{Line: number, Value: value}
	case "total":
		invoice.Total, err = parseTotal(value, number, invoice.Total.Line)
	case "item":
		var item domain.Item
		if item, err = parseItem(value, number); err == nil {
			invoice.Items = append(slices.Clip(invoice.Items), item)
		}
	default:
		err = fmt.Errorf("the field %q is not known", field)
	}
	return invoice, err
}

func once(field string, earlier int) error {
	if earlier > 0 {
		return fmt.Errorf("the field %q was already given on line %d", field, earlier)
	}
	return nil
}

func parseTotal(value string, line, earlier int) (domain.Amount, error) {
	if err := once("total", earlier); err != nil {
		return domain.Amount{Line: line}, err
	}
	cents, err := domain.ParseCents(value)
	return domain.Amount{Line: line, Cents: cents}, err
}

func parseItem(value string, line int) (domain.Item, error) {
	parts := strings.Split(value, "|")
	if len(parts) != 3 {
		return domain.Item{}, errors.New("an item needs a name, a quantity and a price, with | between them")
	}
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return domain.Item{}, errors.New("the item has no name")
	}
	quantity, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil || quantity < 0 || quantity > maxQuantity {
		return domain.Item{}, fmt.Errorf("the quantity must be a whole number from 0 to %d", maxQuantity)
	}
	price, err := domain.ParseCents(strings.TrimSpace(parts[2]))
	if err != nil {
		return domain.Item{}, err
	}
	return domain.Item{Line: line, Name: name, Quantity: quantity, Price: price}, nil
}
