# Circle Booking Interview

You are starting with a small Go API that uses Gin, go-pg, PostgreSQL, SQL migrations, and seeded flight data.

The base service runs on port `8080`. The reference solution, if your interviewer runs it separately, runs on port `8081`.

## Workflow

In one terminal window, start the database and API:

```sh
cd base
make serve
```

In a second terminal window, use this file as the prompt and implement the booking flow in the same repository.

The starter already supports:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/flights/CIR100
```

## Required Task

Implement a successful booking flow by adding an endpoint such as:

```http
POST /flights/:flight_id/book
```

Request body:

```json
{
  "passenger_name": "Jane Doe",
  "ticket_count": 1
}
```

Expected behavior:

- Validate the request body.
- Find the flight by `flight_id`.
- Ensure `ticket_count > 0`.
- Ensure enough tickets remain.
- Decrement the flight ticket count.
- Persist booking information.
- Return a successful booking confirmation.
- Avoid overselling when multiple requests happen concurrently.

Concurrency must be handled with a database transaction and row-level locking, for example by locking the selected flight row with `SELECT ... FOR UPDATE` before checking and decrementing ticket inventory.

You should be able to demonstrate a successful booking with `curl`.

## Optional Follow-Up

Booking by `source`, `destination`, and date is optional only and is not required for the base interview success criteria.

Possible bonus endpoint:

```http
POST /bookings/cheapest
```

Request body:

```json
{
  "source": "SFO",
  "destination": "LAX",
  "date": "2026-05-26",
  "passenger_name": "Jane Doe",
  "ticket_count": 1
}
```

Expected bonus behavior:

- Find the cheapest available flight for the `source`, `destination`, and date.
- Ignore sold-out flights.
- Lock the selected row.
- Decrement tickets.
- Persist the booking.
- Return a confirmation.
