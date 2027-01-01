# cellar

Keeps the stock list of a wine cellar in one JSON file.

    cellar [--file cellar.json] stock [--shelf RED]
    cellar [--file cellar.json] take [--count 2] RED-0001

The part of a SKU before the dash names the shelf the wine lies on. The stock
file holds the shelves with their limits, and the wines:

    {
      "shelves": [{"code": "RED", "limit": 120}],
      "wines": [{"sku": "RED-0001", "name": "Barolo", "vintage": "2016", "count": 4}]
    }

Exit codes: 0 done, 1 the cellar refused the change, 2 wrong usage or a file
that cannot be read or written.
