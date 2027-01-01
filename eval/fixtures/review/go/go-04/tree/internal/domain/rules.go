package domain

import "fmt"

// CheckInvoice applies the rules that need only the invoice itself.
func CheckInvoice(invoice Invoice) []Problem {
	problems := missingFields(invoice)
	for _, item := range invoice.Items {
		if item.Quantity == 0 {
			problems = append(problems, Problem{SeverityWarning, invoice.File, item.Line, "quantity",
				fmt.Sprintf("item %q has the quantity 0", item.Name)})
		}
	}
	sum := itemSum(invoice.Items)
	if !invoice.Damaged && invoice.Total.Line > 0 && sum != invoice.Total.Cents {
		problems = append(problems, Problem{SeverityError, invoice.File, invoice.Total.Line, "total",
			fmt.Sprintf("the total is %s, but the items add up to %s", invoice.Total.Cents, sum)})
	}
	return problems
}

func missingFields(invoice Invoice) []Problem {
	var problems []Problem
	missing := func(severity Severity, field string) {
		problems = append(problems, Problem{severity, invoice.File, 0, "missing", fmt.Sprintf("there is no %q line", field)})
	}
	if invoice.Number.Line == 0 {
		missing(SeverityError, "number")
	}
	if invoice.Customer.Line == 0 {
		missing(SeverityWarning, "customer")
	}
	if len(invoice.Items) == 0 && !invoice.Damaged {
		missing(SeverityError, "item")
	}
	if invoice.Total.Line == 0 {
		missing(SeverityError, "total")
	}
	return problems
}

func itemSum(items []Item) Cents {
	var sum Cents
	for _, item := range items {
		sum += Cents(item.Quantity) * item.Price
	}
	return sum
}

// CheckNumbers finds invoice numbers that more than one file uses. The first
// file keeps the number and the later ones get the problem.
func CheckNumbers(invoices []Invoice) []Problem {
	var problems []Problem
	owner := make(map[string]string, len(invoices))
	for _, invoice := range invoices {
		number := invoice.Number
		if number.Line == 0 {
			continue
		}
		first, used := owner[number.Value]
		if !used {
			owner[number.Value] = invoice.File
			continue
		}
		problems = append(problems, Problem{SeverityError, invoice.File, number.Line, "duplicate",
			fmt.Sprintf("number %q is already used by %s", number.Value, first)})
	}
	return problems
}
