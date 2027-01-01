# ledgerline

Checks a folder of invoices and prints the problems it finds.

    ledgerline FOLDER

An invoice is a text file whose name ends in `.inv`:

    number: 2026-014
    customer: Harbour Bakery
    item: Flour 25 kg | 3 | 18.40
    item: Delivery | 1 | 9.00
    total: 64.20

An item has a name, a quantity and a price for one. Lines that start with `#`
are comments. Files with other names are listed as skipped.

Exit status: 0 if no errors were found (there may be warnings), 1 if the work
could not be done, 2 for a wrong command line, 3 if errors were found.
