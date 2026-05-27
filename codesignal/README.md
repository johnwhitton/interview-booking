# Circle Booking Interview: CodeSignal Version

This is the CodeSignal-compatible version of the booking interview. It uses only in-memory Go data structures and the standard library, so it can run in a browser-based coding environment.

There is no Docker, PostgreSQL, Gin, REST server, go-pg, SQL migration, or Makefile workflow in this version.

## Architecture

The exercise models the same booking problem with plain Go types:

- `Flight` represents a flight and remaining ticket inventory.
- `Booking` represents a completed booking.
- `Store` holds seeded flights and completed bookings.
- `Store.mu` protects shared in-memory state from concurrent goroutines.

The store is initialized with seeded flight data by `NewStore()`.

Concurrency is tested with goroutines. `sync.Mutex` represents the same critical-section concept as `SELECT ... FOR UPDATE` in the PostgreSQL service: one booking attempt can read, check, decrement, and record the booking at a time.

## Existing Functionality

The starter defines the core data model:

```go
type Flight struct {
    FlightID    string
    Carrier     string
    Source      string
    Destination string
    Time        time.Time
    TicketCount int
    PriceCents  int
}

type Booking struct {
    BookingID       string
    FlightID        string
    PassengerName   string
    TicketCount     int
    TotalPriceCents int
}

type Store struct {
    mu       sync.Mutex
    flights  map[string]*Flight
    bookings []Booking
}
```

The test suite describes the required behavior.

## Your Task

Implement:

```go
func (s *Store) BookFlight(flightID string, passengerName string, ticketCount int) (Booking, error)
```

Expected behavior:

- Validate `passengerName` is non-empty.
- Validate `ticketCount > 0`.
- Return an error if the flight does not exist.
- Return an error if there are not enough tickets.
- Decrement the flight's remaining ticket count.
- Create a booking.
- Append the booking to the store.
- Return the booking confirmation.
- Prevent overselling when multiple goroutines book the same flight concurrently.

## Hints

- Use `sync.Mutex` to protect the critical section.
- The lock must cover read flight, check tickets, decrement tickets, and append booking.
- If availability is checked before locking, two goroutines may both see the same remaining ticket.
- This mirrors the repository version's `SELECT ... FOR UPDATE` database row lock.
- Keep validation errors distinct enough for tests to verify the behavior.

## Run The Tests

```sh
cd codesignal
go test ./...
```

## Optional Follow-Up

Booking by `source`, `destination`, and date is optional only.

Possible follow-up:

```go
func (s *Store) BookCheapestFlight(source, destination, date, passengerName string, ticketCount int) (Booking, error)
```

This should find the cheapest available flight for the `source`, `destination`, and date, ignore flights without enough tickets, protect the booking operation with the same mutex, decrement tickets, store the booking, and return a confirmation.
