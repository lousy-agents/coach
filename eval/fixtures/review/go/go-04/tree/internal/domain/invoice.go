package domain

// Entry is a text value and the line it stands on. Line is 0 if the invoice
// does not have the field.
type Entry struct {
	Line  int
	Value string
}

// Amount is a sum of money and the line it stands on.
type Amount struct {
	Line  int
	Cents Cents
}

// Item is one position of an invoice.
type Item struct {
	Line     int
	Name     string
	Quantity int64
	Price    Cents
}

// Invoice is the content of one invoice file.
type Invoice struct {
	File     string
	Number   Entry
	Customer Entry
	Items    []Item
	Total    Amount
	// Damaged is set if some lines could not be understood, so that the
	// sum cannot be trusted.
	Damaged bool
}
