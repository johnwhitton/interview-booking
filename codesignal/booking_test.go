package main

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestBookFlightSuccess(t *testing.T) {
	store := NewStore()

	booking, err := store.BookFlight("CIR100", "Jane Doe", 1)
	if err != nil {
		t.Fatalf("BookFlight returned error: %v", err)
	}

	if booking.BookingID == "" {
		t.Fatal("expected booking id")
	}
	if booking.FlightID != "CIR100" {
		t.Fatalf("expected flight CIR100, got %q", booking.FlightID)
	}
	if booking.PassengerName != "Jane Doe" {
		t.Fatalf("expected passenger name to be stored")
	}
	if booking.TicketCount != 1 {
		t.Fatalf("expected 1 ticket, got %d", booking.TicketCount)
	}
	if booking.TotalPriceCents != 12900 {
		t.Fatalf("expected total 12900, got %d", booking.TotalPriceCents)
	}
	if len(store.bookings) != 1 {
		t.Fatalf("expected 1 stored booking, got %d", len(store.bookings))
	}
}

func TestBookFlightDecrementsTicketCount(t *testing.T) {
	store := NewStore()

	before := store.flights["CIR100"].TicketCount
	_, err := store.BookFlight("CIR100", "Jane Doe", 2)
	if err != nil {
		t.Fatalf("BookFlight returned error: %v", err)
	}

	after := store.flights["CIR100"].TicketCount
	if after != before-2 {
		t.Fatalf("expected ticket count %d, got %d", before-2, after)
	}
}

func TestBookFlightInvalidTicketCount(t *testing.T) {
	store := NewStore()

	_, err := store.BookFlight("CIR100", "Jane Doe", 0)
	if !errors.Is(err, ErrInvalidTicketCount) {
		t.Fatalf("expected ErrInvalidTicketCount, got %v", err)
	}
}

func TestBookFlightMissingPassengerName(t *testing.T) {
	store := NewStore()

	_, err := store.BookFlight("CIR100", "   ", 1)
	if !errors.Is(err, ErrInvalidPassengerName) {
		t.Fatalf("expected ErrInvalidPassengerName, got %v", err)
	}
}

func TestBookFlightUnknownFlight(t *testing.T) {
	store := NewStore()

	_, err := store.BookFlight("NOPE", "Jane Doe", 1)
	if !errors.Is(err, ErrFlightNotFound) {
		t.Fatalf("expected ErrFlightNotFound, got %v", err)
	}
}

func TestBookFlightInsufficientTickets(t *testing.T) {
	store := NewStore()

	_, err := store.BookFlight("CIR101", "Jane Doe", 3)
	if !errors.Is(err, ErrInsufficientTickets) {
		t.Fatalf("expected ErrInsufficientTickets, got %v", err)
	}
}

func TestBookFlightSoldOutFlight(t *testing.T) {
	store := NewStore()

	_, err := store.BookFlight("CIR400", "Jane Doe", 1)
	if !errors.Is(err, ErrInsufficientTickets) {
		t.Fatalf("expected ErrInsufficientTickets, got %v", err)
	}
}

func TestBookFlightConcurrentDoesNotOversell(t *testing.T) {
	store := &Store{
		flights: map[string]*Flight{
			"ONE": {
				FlightID:    "ONE",
				Carrier:     "Circle Air",
				Source:      "SFO",
				Destination: "LAX",
				Time:        time.Date(2026, 5, 26, 8, 0, 0, 0, time.UTC),
				TicketCount: 1,
				PriceCents:  10000,
			},
		},
		bookings: []Booking{},
	}

	var wg sync.WaitGroup
	errs := make(chan error, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.BookFlight("ONE", "Concurrent Tester", 1)
			errs <- err
		}()
	}

	wg.Wait()
	close(errs)

	successes := 0
	failures := 0
	for err := range errs {
		if err == nil {
			successes++
			continue
		}
		if errors.Is(err, ErrInsufficientTickets) {
			failures++
			continue
		}
		t.Fatalf("unexpected error: %v", err)
	}

	if successes != 1 {
		t.Fatalf("expected exactly 1 success, got %d", successes)
	}
	if failures != 9 {
		t.Fatalf("expected exactly 9 failures, got %d", failures)
	}
	if store.flights["ONE"].TicketCount != 0 {
		t.Fatalf("expected final ticket count 0, got %d", store.flights["ONE"].TicketCount)
	}
	if len(store.bookings) != 1 {
		t.Fatalf("expected exactly 1 stored booking, got %d", len(store.bookings))
	}
}

func TestBookCheapestFlightOptionalFollowUp(t *testing.T) {
	store := NewStore()

	booking, err := store.BookCheapestFlight("SFO", "LAX", "2026-05-26", "Jane Doe", 1)
	if err != nil {
		t.Fatalf("BookCheapestFlight returned error: %v", err)
	}

	if booking.FlightID != "CIR101" {
		t.Fatalf("expected cheapest SFO-LAX flight CIR101, got %q", booking.FlightID)
	}
}
