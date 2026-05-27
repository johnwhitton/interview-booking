# Proctor Guide

This file is for the interviewer only. The candidate should work from `booking/base/INTERVIEW.md`.

The base starter and candidate implementation run on port `8080` by default. The reference solution runs on port `8081` by default.

## Evaluation Checklist

- The candidate keeps the existing `GET /health` and `GET /flights/:flight_id` behavior working.
- The candidate implements the required `POST /flights/:flight_id/book` flow.
- The request body validates `passenger_name` and `ticket_count`.
- The booking flow finds the flight by `flight_id`.
- The booking flow rejects `ticket_count <= 0`.
- The booking flow rejects unavailable or insufficient inventory.
- The booking flow decrements `flights.ticket_count`.
- The booking flow persists a booking record.
- The inventory decrement and booking insert happen in one transaction.
- The selected flight row is locked before inventory is checked.
- Concurrent requests cannot oversell.
- Unexpected database errors are logged and returned as clean `500` responses.

## Expected SQL Transaction Pattern

Strong solutions use this ordering:

```sql
BEGIN;

SELECT *
FROM flights
WHERE flight_id = $1
FOR UPDATE;

-- Check ticket_count after the row lock is acquired.

UPDATE flights
SET ticket_count = ticket_count - $2,
    updated_at = NOW()
WHERE flight_id = $1;

INSERT INTO bookings (...);

COMMIT;
```

The important property is not the exact SQL text. The important property is that the row lock serializes all bookings for the same flight before checking and decrementing inventory.

## Concurrency Testing Guidance

Use a fresh database and a one-ticket flight:

```sh
cd base
make db-reset
make serve
```

Then run concurrent booking requests from a second terminal against the candidate/base service on port `8080`:

```sh
seq 1 5 | xargs -n1 -P5 -I{} curl -s -o /tmp/circle-booking-{}.json -w "%{http_code}\n" \
  -X POST http://localhost:8080/flights/CIR300/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Concurrent Tester","ticket_count":1}'
```

Inspect final state:

```sh
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT flight_id, ticket_count FROM flights WHERE flight_id = 'CIR300';"

docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT COUNT(*) AS bookings, COALESCE(SUM(ticket_count), 0) AS booked_tickets FROM bookings WHERE flight_id = 'CIR300';"
```

Expected result: one booking, one booked ticket, and zero remaining tickets.

For the reference solution, you can use the optional helper script after starting the solution server on port `8081`:

```sh
cd solution
./scripts/concurrency_check.sh
```

## Common Candidate Mistakes

- Adds the endpoint but does not persist a booking record.
- Reads the flight, returns to application code, then updates later without a transaction.
- Starts a transaction but does not use row-level locking.
- Uses `SELECT ... FOR UPDATE` after checking inventory, which still leaves a race.
- Decrements inventory with a separate update that can make `ticket_count` negative.
- Treats `ticket_count = 0` or negative counts as valid.
- Returns `200 OK` for invalid requests or sold-out flights without a clear error.
- Does not distinguish flight-not-found from sold-out.
- Stores booking data only in memory.
- Makes `source`, `destination`, and date booking mandatory and spends time away from the required `flight_id` flow.

## Follow-Up Questions

- Why does the row need to be locked before checking `ticket_count`?
- What would happen under PostgreSQL's default `READ COMMITTED` isolation without `FOR UPDATE`?
- Could this be implemented with a single conditional `UPDATE ... WHERE ticket_count >= $n RETURNING *`? What tradeoffs would that have?
- What indexes would you add if `source`, `destination`, and date booking became a primary workflow?
- How would you make booking IDs idempotent for client retries?
- How would you expose booking cancellation while preserving inventory correctness?
- How would you test this without relying only on manual `curl` commands?

## Scoring Rubric

- 4: Complete solution. Correct endpoint, validation, persisted booking, transaction, row-level lock before inventory check, clean errors, and no oversell under concurrency.
- 3: Mostly correct. Persists booking and prevents obvious oversell, but has small gaps in error semantics, response shape, or test coverage.
- 2: Partial. Happy path works, but transaction or locking is missing or flawed.
- 1: Minimal. Endpoint exists but does not persist data or correctly update inventory.
- 0: Does not produce a runnable booking flow.

## Optional Bonus

Booking by `source`, `destination`, and date is optional only. It is a follow-up, not the mandatory task. A strong bonus implementation for `POST /bookings/cheapest` should:

- Filter by `source`, `destination`, and date.
- Ignore sold-out flights.
- Pick the cheapest available flight deterministically.
- Lock the selected row before checking inventory.
- Decrement tickets and insert the booking in one transaction.
