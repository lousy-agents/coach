# parcelgate

HTTP access to shipments: the open ones, kept in memory, and those of earlier
years, read from an SQL archive when one is configured.

    parcelgate -tokens tokens.json [-addr :8080] [-open open.json]
               [-archive-driver NAME -archive-dsn DSN]

`tokens.json` maps bearer tokens to accounts: `{"s3cret": "acme"}`. `open.json`
lists open shipments to start with, by account. Without an archive the service
answers from memory alone.

    GET /v1/shipments/{id}             one shipment of the caller
    GET /v1/carriers/{name}/history    the caller's past shipments with a carrier

Every request needs `Authorization: Bearer <token>`. Every error has the body
`{"error": {"code": "not_found", "message": "..."}}`.
