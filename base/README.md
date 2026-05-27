# Circle Booking Interview

This is the repository-backed version of the booking interview. It gives you a working Go service with a real PostgreSQL database so you can focus on implementing the booking flow.

## Architecture

The starter app includes:

- A Go API server using Gin.
- PostgreSQL started through Docker Compose.
- Database access through go-pg.
- SQL migrations in `migrations/`.
- Seeded flight data in `seeds/`.
- A `Makefile` workflow for starting the database and API together.

At startup, `make serve` starts PostgreSQL if needed, waits for it to be ready, applies the schema, loads seed flights, and starts the API server. The base repo already initializes and populates the database.

The base service listens on port `8080` by default. The reference solution listens on port `8081` by default so both can run at the same time.

## Existing Functionality

The starter already supports querying by `flight_id`:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/flights/CIR100
```

`GET /flights/:flight_id` demonstrates the current REST-to-database flow:

1. Gin receives the request.
2. The handler reads `flight_id` from the URL.
3. go-pg queries PostgreSQL.
4. The API returns the flight as JSON.

The existing `flights` table tracks route, departure time, price, and remaining ticket inventory.

## Your Task

Implement the required successful booking flow by `flight_id`.

Add an endpoint such as:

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

- Validate `passenger_name` is non-empty.
- Validate `ticket_count > 0`.
- Return an error if the flight does not exist.
- Return an error if there are not enough tickets.
- Decrement the flight's remaining ticket count.
- Persist a booking record.
- Return a booking confirmation.
- Prevent overselling when multiple requests book the same flight concurrently.

## Hints

- You will likely need a new `bookings` table migration.
- The inventory decrement and booking insert should happen in the same database transaction.
- The flight row should be locked before checking and decrementing inventory.
- In PostgreSQL, the expected row-locking pattern is `SELECT ... FOR UPDATE`.
- The critical sequence is read flight, check tickets, decrement tickets, insert booking.
- Be careful not to check availability before acquiring the lock.
- Return clear errors for invalid input, missing flights, and insufficient inventory.

## Interview Flow

From `base/`, start the database and API.

Terminal 1:

```sh
make serve
```

Terminal 2:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/flights/CIR100
```

Then the candidate reads:

```sh
INTERVIEW.md
```

The candidate implements booking by `flight_id`, then demonstrates the new endpoint with `curl`.

To reset the local PostgreSQL volume between attempts, run:

```sh
make db-reset
```

## Optional Follow-Up

Booking by `source`, `destination`, and date is optional only. The required interview task is booking by `flight_id`.

Possible follow-up:

```http
POST /bookings/cheapest
```

This would find the cheapest available flight for a `source`, `destination`, and date, ignore sold-out flights, lock the selected row, decrement tickets, persist the booking, and return a confirmation.
