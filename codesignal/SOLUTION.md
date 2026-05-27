# CodeSignal Solution Guide

This version should be solved with in-memory data structures and `sync.Mutex`. No database or web server is involved.

## Expected Implementation

`BookFlight` should:

- Trim and validate `passengerName`.
- Reject `ticketCount <= 0`.
- Lock the store mutex before reading the flight inventory.
- Look up the flight by `flightID`.
- Check whether enough tickets remain while still holding the lock.
- Decrement `TicketCount`.
- Create a `Booking` with a unique `BookingID`.
- Append the booking to `Store.bookings`.
- Return the booking.

## Locking Strategy

The mutex must cover the full read/check/update/write sequence:

```go
s.mu.Lock()
defer s.mu.Unlock()

flight := s.flights[flightID]
// check availability
// decrement flight.TicketCount
// append booking
```

This mirrors the repo version:

- PostgreSQL/Gin version: `SELECT ... FOR UPDATE` locks the selected row.
- CodeSignal version: `sync.Mutex` locks the in-memory store.

The concept is the same: only one booking attempt can make an inventory decision for the protected data at a time.

If the code checks ticket availability before acquiring the lock, two goroutines can both see one remaining ticket and both book it.

## Expected Test Behavior

The tests should verify:

- Successful booking returns a confirmation.
- Ticket count decrements by the requested amount.
- Invalid ticket count fails.
- Missing passenger name fails.
- Unknown flight fails.
- Insufficient tickets fail.
- Sold-out flight fails.
- Concurrent booking does not oversell.

The concurrency test creates a one-ticket flight, launches 10 goroutines, and expects:

- Exactly 1 success.
- Exactly 9 failures.
- Final ticket count is 0.
- Exactly 1 booking is stored.

## Common Mistakes

- Validating `ticketCount == 0` but allowing negative ticket counts.
- Checking inventory outside the mutex.
- Locking only the decrement, not the read/check/update sequence.
- Returning a booking without appending it to the store.
- Decrementing tickets before checking availability.
- Forgetting to trim or validate passenger names.
- Treating a sold-out flight as not found.
- Using package-level global state that leaks across tests.

## Optional Follow-Up

`BookCheapestFlight` is optional only. A strong implementation filters by `source`, `destination`, and date, ignores flights without enough tickets, chooses the cheapest flight deterministically, and then performs the booking while holding the same lock.
