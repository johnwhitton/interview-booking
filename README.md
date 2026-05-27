# Circle Booking Interview

This repository contains three versions of the same booking interview:

- `base/`: the repository the interviewee starts with for the full Go/Gin/PostgreSQL version.
- `solution/`: a complete reference implementation for interviewer comparison.
- `codesignal/`: a browser-friendly CodeSignal version using only in-memory Go data structures.

Use `base/` for a realistic service interview. Use `codesignal/` when the interview platform cannot run Docker, PostgreSQL, or a web server.

The `base/` service listens on port `8080` by default. The `solution/` service listens on port `8081` by default so both can run at the same time.

## Requirements

- Go 1.23 or newer.
- Docker with Docker Compose for the `base/` and `solution/` PostgreSQL-backed services.
- No external services are required for `codesignal/`.

## Repo Map

```text
interview-booking/
├── base/        # Candidate starter repo
├── solution/    # Interviewer reference implementation
└── codesignal/  # CodeSignal/browser-friendly version
```

## Quickstart

From the repository root, run the full validation suite:

```sh
make test
```

Start the base candidate service:

```sh
cd base
make serve
```

Then verify the starter API from another terminal:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/flights/CIR100
```

To run the reference solution:

```sh
cd solution
make serve
```

Then verify the completed booking endpoint from another terminal:

```sh
curl -i -X POST http://localhost:8081/flights/CIR100/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":1}'
```

## Architecture

The PostgreSQL-backed `base/` and `solution/` services use the same request path:

```mermaid
flowchart LR
    Client[curl / HTTP Client] --> Gin[Gin Router]
    Gin --> Handler[Flight / Booking Handler]
    Handler --> Repo[Repository Layer]
    Repo --> GoPG[go-pg]
    GoPG --> Postgres[(PostgreSQL)]
```

The booking solution protects inventory by holding the database lock for the full booking decision:

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant DB

    Client->>API: POST /flights/:flight_id/book
    API->>DB: BEGIN
    API->>DB: SELECT flight FOR UPDATE
    API->>DB: Check ticket_count
    API->>DB: UPDATE flights SET ticket_count = ticket_count - n
    API->>DB: INSERT booking
    API->>DB: COMMIT
    API-->>Client: Booking confirmation
```

## Interview Goal

The candidate should implement a successful flight booking flow.

Required task:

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
- Decrement remaining tickets.
- Persist booking information.
- Return a booking confirmation.
- Prevent overselling under concurrent requests.

The core concept is protecting the read/check/update/write sequence. In the PostgreSQL version, this should be done with a transaction and row-level locking, usually `SELECT ... FOR UPDATE`. In the CodeSignal version, this is done with `sync.Mutex`.

## Directory Roles

### `base/`

This is the candidate starter repo. It already includes:

- Working Go server.
- Gin routing.
- go-pg database access.
- PostgreSQL Docker Compose setup.
- SQL migration for flights.
- Seeded flight data.
- `GET /health`.
- `GET /flights/:flight_id`.
- Candidate-facing `README.md` and `INTERVIEW.md`.

It intentionally does not include the final booking solution.

### `solution/`

This is for the interviewer only. It includes:

- The same base setup.
- Completed booking endpoint.
- Bookings table migration.
- Transaction-safe booking logic.
- Row-level locking with `SELECT ... FOR UPDATE`.
- Complete error handling.
- `SOLUTION.md`.
- `PROCTOR.md`.

Use this repo to compare against the candidate's implementation and to calibrate expected behavior.

### `codesignal/`

This is the CodeSignal-compatible version. It includes:

- Plain Go structs.
- In-memory seeded flights.
- `Store.BookFlight`.
- Mutex-based concurrency protection.
- Unit tests.
- Candidate-facing `README.md` and `INTERVIEW.md`.
- `SOLUTION.md`.

It does not require Docker, PostgreSQL, Gin, go-pg, SQL migrations, or a Makefile.

## Verify The Repository

From the repository root:

```sh
make test
```

## How To Run The Base Starter

Terminal 1:

```sh
cd base
make serve
```

Terminal 2:

```sh
curl http://localhost:8080/health
curl http://localhost:8080/flights/CIR100
```

The candidate should read:

```sh
base/README.md
base/INTERVIEW.md
```

## How To Run The Reference Solution

The solution runs on separate ports so it can run beside `base/`.

Terminal 1:

```sh
cd solution
make serve
```

Terminal 2:

```sh
curl http://localhost:8081/health
curl http://localhost:8081/flights/CIR100
curl -i -X POST http://localhost:8081/flights/CIR100/book \
  -H 'Content-Type: application/json' \
  -d '{"passenger_name":"Jane Doe","ticket_count":1}'
```

Read these before proctoring:

```sh
solution/SOLUTION.md
solution/PROCTOR.md
```

## How To Run The CodeSignal Version

```sh
cd codesignal
go test ./...
```

Candidate-facing docs:

```sh
codesignal/README.md
codesignal/INTERVIEW.md
```

## What To Ask The Interviewee

Start with the required task:

"Implement a booking endpoint for a specific flight ID. The booking should validate input, reject missing or insufficient inventory, decrement remaining tickets, persist the booking, and return a confirmation."

Then clarify the concurrency requirement:

"Multiple clients may book the same flight at the same time. How will your implementation avoid overselling?"

Expected discussion points:

- The inventory check and decrement must be atomic.
- The booking insert and inventory update should be in one transaction.
- The selected flight row should be locked before checking availability.
- In PostgreSQL, `SELECT ... FOR UPDATE` is an appropriate locking strategy.
- In the CodeSignal version, a `sync.Mutex` protects the same critical section.

Good follow-up questions:

- What happens if you check `ticket_count` before acquiring the lock?
- What should the API return when the flight does not exist?
- What should it return when the flight exists but is sold out?
- How would you test that concurrent requests cannot oversell?
- Could a conditional `UPDATE ... WHERE ticket_count >= ? RETURNING *` also work?
- How would you make booking retries idempotent?

## Evaluation Checklist

Strong solutions should include:

- Input validation for passenger name and ticket count.
- Flight lookup by `flight_id`.
- Clear not-found behavior.
- Clear insufficient-inventory behavior.
- A durable booking record.
- Inventory decrement.
- One transaction for booking insert and inventory update.
- Row-level locking before checking inventory.
- Clean error handling for unexpected database failures.
- A manual or automated concurrency test.

Common mistakes:

- Only updating ticket count without storing a booking.
- Storing bookings only in memory in the repo version.
- Checking inventory outside the transaction.
- Starting a transaction but not locking the row.
- Locking after the availability check.
- Allowing `ticket_count <= 0`.
- Returning success for sold-out flights.
- Spending too much time on optional `source`, `destination`, and date booking before completing `flight_id` booking.

## Optional Follow-Up

The optional task is booking the cheapest available flight by `source`, `destination`, and date:

```http
POST /bookings/cheapest
```

This is not required for a successful interview. Use it only after the candidate has completed the mandatory booking flow by `flight_id`.
