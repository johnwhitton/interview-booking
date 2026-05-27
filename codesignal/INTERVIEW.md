# Circle Booking Interview: CodeSignal Version

This is the browser-friendly CodeSignal version of the Circle booking interview. It does not use Docker, PostgreSQL, Gin, go-pg, SQL migrations, or a Makefile.

The exercise uses in-memory seeded flight data and ordinary Go types. The goal is to implement the same core booking logic as the repository version while staying compatible with a coding-test environment.

## Main Task

Implement:

```go
func (s *Store) BookFlight(flightID string, passengerName string, ticketCount int) (Booking, error)
```

Expected behavior:

- Validate `passengerName` is non-empty.
- Validate `ticketCount > 0`.
- Return an error if the flight does not exist.
- Return an error if there are not enough tickets.
- Decrement the flight ticket count.
- Create a booking.
- Append the booking to the store.
- Return the booking confirmation.
- Be safe when multiple goroutines try to book the same flight concurrently.

## Concurrency Requirement

The key challenge is preventing overselling.

In the PostgreSQL/Gin version, the booking flow uses a database transaction and row-level locking with `SELECT ... FOR UPDATE`.

In this CodeSignal version, use `sync.Mutex` to protect the same critical section.

The lock must cover the full read/check/update/write sequence:

1. Read the flight.
2. Check remaining tickets.
3. Decrement tickets.
4. Append the booking.

If those steps are not protected together, concurrent goroutines can observe stale inventory and oversell the flight.

## Seed Data

`NewStore()` returns a store with 10 seeded flights, realistic airport codes, varied prices, varied ticket counts, and at least one sold-out flight.

## Optional Follow-Up

Booking by `source`, `destination`, and date is optional only and is not required for the main task.

Possible follow-up function:

```go
func (s *Store) BookCheapestFlight(source, destination, date, passengerName string, ticketCount int) (Booking, error)
```

Expected optional behavior:

- Find the cheapest available flight for the `source`, `destination`, and date.
- Ignore sold-out flights.
- Protect the selected booking operation with the same mutex.
- Decrement tickets.
- Persist the booking in memory.
- Return a confirmation.

## How To Run

```sh
go test ./...
```
