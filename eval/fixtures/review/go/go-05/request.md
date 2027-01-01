Add `POST /v1/shipments` and `GET /v1/shipments/{id}/label`. Requirements: the caller comes from the existing auth middleware; only the owner may read a label, and anyone else gets the same 404 as for an unknown id; an unknown field in the body is 400; when the store fails, answer 503 with the standard error body, never an empty result; an `Idempotency-Key` seen before returns the first shipment. The use cases and the store are written.

Some details:

- The body of the POST is `{"carrier": "dhl", "weight_grams": 700, "to": {"name": "...", "street": "...", "postal_code": "...", "city": "..."}}`. A body that is not such JSON, or that breaks a rule for a shipment, is 400. A body over 64 KiB is 413.
- A new shipment answers 201 with the same JSON that `GET /v1/shipments/{id}` gives, and a `Location` header with its path. A key that this caller has used before answers 200 with the first shipment. Keys belong to the caller: the same key from another account opens a shipment of its own.
- The label answers 200 with the text of the label as `text/plain; charset=utf-8`. Only open shipments have one; for an archived shipment it is the 404 too.
- Every error has the standard body `{"error": {"code": "...", "message": "..."}}` as `application/json`, unknown routes included. Do not show the internal error of the store to the caller.
- `SaveLabel` is for the label printer, which comes later. Leave it unused for now.
