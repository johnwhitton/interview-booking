# Solution Verification Guide

Use this guide to check an interviewee's implementation against the expected booking behavior. The base starter listens on port `8080` by default. The reference implementation in this directory listens on port `8081` by default so it can run beside the starter.

## Expected Endpoint

```http
POST /flights/:flight_id/book
```

Booking by `flight_id` is the required task. Booking by `source`, `destination`, and date is optional only.

Request body:

```json
{
  "passenger_name": "Jane Doe",
  "ticket_count": 1
}
```

Expected successful response shape:

```json
{
  "booking_id": "book_...",
  "flight_id": "CIR100",
  "passenger_name": "Jane Doe",
  "ticket_count": 1,
  "remaining_tickets": 4,
  "total_price_cents": 12900
}
```

The exact `booking_id` may differ.

## Required Database Changes

The submitted solution should add a persisted bookings table or equivalent durable booking storage. A strong relational schema includes:

- Unique booking identifier.
- Flight identifier or foreign key.
- Passenger name.
- Booked ticket count.
- Total price or enough data to reconstruct it.
- Created timestamp.

After a successful booking:

- The flight's `ticket_count` is decremented by the booked amount.
- A booking record is inserted.
- Both changes happen in the same transaction.

## Expected Transaction Pattern

The critical section should use a database transaction and row-level locking:

```sql
BEGIN;

SELECT *
FROM flights
WHERE flight_id = $1
FOR UPDATE;

-- Validate enough tickets remain while the row lock is held.

UPDATE flights
SET ticket_count = ticket_count - $2,
    updated_at = NOW()
WHERE flight_id = $1;

INSERT INTO bookings (...);

COMMIT;
```

The lock must be acquired before checking inventory. If the candidate checks inventory outside the transaction or without `FOR UPDATE`, concurrent requests can oversell.

## Expected Error Handling

Check for:

- `400 Bad Request` for invalid JSON.
- `400 Bad Request` for missing `passenger_name`.
- `400 Bad Request` for `ticket_count <= 0`.
- `404 Not Found` when the flight does not exist.
- `409 Conflict` or another clear client error when not enough tickets remain.
- `500 Internal Server Error` with a clean response for unexpected database errors.

## Fast Verification

Start the reference implementation:

```sh
cd solution
make serve
```

Book one ticket from another terminal:

```sh
curl -i -X POST http://localhost:8081/flights/CIR100/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":1}'
```

Check inventory and bookings:

```sh
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT flight_id, ticket_count FROM flights WHERE flight_id = 'CIR100';"

docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT booking_id, flight_id, passenger_name, ticket_count, total_price_cents, created_at FROM bookings ORDER BY created_at, booking_id;"
```

## Curl Verification

Run the reference implementation:

```sh
cd solution
make serve
```

In another terminal, use port `8081` for the reference implementation. Use the same routes on port `8080` when validating a candidate implementation running from `base/`.

```sh
curl -i http://localhost:8081/health
curl -i http://localhost:8081/flights/CIR100
```

Successful booking:

```sh
curl -i -X POST http://localhost:8081/flights/CIR100/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":1}'
```

Invalid ticket count:

```sh
curl -i -X POST http://localhost:8081/flights/CIR100/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":0}'
```

Unknown flight:

```sh
curl -i -X POST http://localhost:8081/flights/NOPE/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":1}'
```

Sold-out flight:

```sh
curl -i -X POST http://localhost:8081/flights/CIR400/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":1}'
```

## SQL Verification

Inspect remaining inventory:

```sh
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT flight_id, ticket_count FROM flights ORDER BY flight_id;"
```

Inspect bookings:

```sh
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT booking_id, flight_id, passenger_name, ticket_count, total_price_cents, created_at FROM bookings ORDER BY created_at, booking_id;"
```

Check booked totals by flight:

```sh
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT flight_id, SUM(ticket_count) AS booked_tickets FROM bookings GROUP BY flight_id ORDER BY flight_id;"
```

## Concurrency Verification

Use a flight with a small inventory, such as `CIR300`, which starts with one ticket:

```sh
seq 1 5 | xargs -n1 -P5 -I{} curl -s -o /tmp/circle-booking-{}.json -w "%{http_code}\n" \
  -X POST http://localhost:8081/flights/CIR300/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Concurrent Tester","ticket_count":1}'
```

Expected result:

- Exactly one request succeeds.
- The rest fail with a clear insufficient-inventory response.
- `flights.ticket_count` for `CIR300` never goes below zero.
- The bookings table contains no more booked tickets than the original inventory.

Reset the current database between scenarios if needed:

```sh
make db-reset
make serve
```
