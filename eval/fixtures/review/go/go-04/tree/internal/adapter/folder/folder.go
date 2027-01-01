// Package folder reads invoices from the files of a folder.
package folder

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"example.com/ledgerline/internal/domain"
)

const (
	invoiceSuffix = ".inv"
	maxFileBytes  = 1 << 20
)

// Source reads invoice files.
type Source struct{}

// ReadFolder reads every invoice directly under path. A file that cannot be
// read is skipped, so that one of them does not hide problems in the others.
func (Source) ReadFolder(path string) ([]domain.Invoice, []domain.Problem, []domain.Skipped, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, nil, nil, err
	}
	var invoices []domain.Invoice
	var problems []domain.Problem
	var skipped []domain.Skipped
	for _, entry := range entries {
		name := entry.Name()
		if reason := skipReason(entry); reason != "" {
			skipped = append(skipped, domain.Skipped{File: name, Reason: reason})
			continue
		}
		text, err := invoiceText(filepath.Join(path, name))
		if err != nil {
			skipped = append(skipped, domain.Skipped{File: name, Reason: plainReason(err)})
			continue
		}
		invoice, found := parseInvoice(name, text)
		invoices = append(invoices, invoice)
		problems = append(problems, found...)
	}
	return invoices, problems, skipped, nil
}

func skipReason(entry fs.DirEntry) string {
	switch {
	case !entry.Type().IsRegular():
		return "not a regular file"
	case filepath.Ext(entry.Name()) != invoiceSuffix:
		return "the name does not end in " + invoiceSuffix
	}
	return ""
}

// plainReason drops the path from an error, because the report names the file.
func plainReason(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		err = pathErr.Err
	}
	return err.Error()
}

func invoiceText(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	var text strings.Builder
	switch _, err := io.CopyN(&text, file, maxFileBytes+1); {
	case err == nil:
		return "", errors.New("larger than 1 MiB")
	case !errors.Is(err, io.EOF):
		return "", err
	}
	return text.String(), nil
}
