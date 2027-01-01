package app

import (
	"fmt"

	"example.com/ledgerline/internal/domain"
)

// InvoiceSource reads the invoices of a folder, in the order of their names. The
// problems it returns are about lines that it could not understand.
type InvoiceSource interface {
	ReadFolder(path string) ([]domain.Invoice, []domain.Problem, []domain.Skipped, error)
}

// Auditor checks folders of invoices.
type Auditor struct {
	source InvoiceSource
}

func NewAuditor(source InvoiceSource) *Auditor {
	return &Auditor{source: source}
}

// Audit reads the folder and applies every rule to it.
func (a *Auditor) Audit(folder string) (domain.Findings, error) {
	invoices, problems, skipped, err := a.source.ReadFolder(folder)
	if err != nil {
		return domain.Findings{}, fmt.Errorf("read invoices: %w", err)
	}
	for _, invoice := range invoices {
		problems = append(problems, domain.CheckInvoice(invoice)...)
	}
	problems = append(problems, domain.CheckNumbers(invoices)...)
	return domain.Findings{Invoices: len(invoices), Problems: problems, Skipped: skipped}, nil
}
