package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidPassengerName = errors.New("passenger_name is required")
	ErrInvalidTicketCount   = errors.New("ticket_count must be greater than zero")
	ErrFlightNotFound       = errors.New("flight not found")
	ErrInsufficientTickets  = errors.New("not enough tickets remaining")
)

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

func NewStore() *Store {
	return &Store{
		flights:  seededFlights(),
		bookings: []Booking{},
	}
}

func (s *Store) BookFlight(flightID string, passengerName string, ticketCount int) (Booking, error) {
	passengerName = strings.TrimSpace(passengerName)
	if passengerName == "" {
		return Booking{}, ErrInvalidPassengerName
	}
	if ticketCount <= 0 {
		return Booking{}, ErrInvalidTicketCount
	}

	// In the Postgres/Gin version, concurrency is handled with SELECT ... FOR UPDATE.
	// In this CodeSignal version, concurrency is handled with sync.Mutex.
	// The concept is the same: protect the read/check/update sequence.
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.bookFlightLocked(flightID, passengerName, ticketCount)
}

func (s *Store) BookCheapestFlight(source, destination, date, passengerName string, ticketCount int) (Booking, error) {
	passengerName = strings.TrimSpace(passengerName)
	if passengerName == "" {
		return Booking{}, ErrInvalidPassengerName
	}
	if ticketCount <= 0 {
		return Booking{}, ErrInvalidTicketCount
	}

	travelDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return Booking{}, fmt.Errorf("invalid date: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	var candidates []*Flight
	for _, flight := range s.flights {
		if flight.Source != source {
			continue
		}
		if flight.Destination != destination {
			continue
		}
		if !sameDate(flight.Time, travelDate) {
			continue
		}
		if flight.TicketCount < ticketCount {
			continue
		}
		candidates = append(candidates, flight)
	}

	if len(candidates) == 0 {
		return Booking{}, ErrFlightNotFound
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].PriceCents != candidates[j].PriceCents {
			return candidates[i].PriceCents < candidates[j].PriceCents
		}
		if !candidates[i].Time.Equal(candidates[j].Time) {
			return candidates[i].Time.Before(candidates[j].Time)
		}
		return candidates[i].FlightID < candidates[j].FlightID
	})

	return s.bookFlightLocked(candidates[0].FlightID, passengerName, ticketCount)
}

func (s *Store) bookFlightLocked(flightID string, passengerName string, ticketCount int) (Booking, error) {
	flight, ok := s.flights[flightID]
	if !ok {
		return Booking{}, ErrFlightNotFound
	}
	if flight.TicketCount < ticketCount {
		return Booking{}, ErrInsufficientTickets
	}

	flight.TicketCount -= ticketCount

	booking := Booking{
		BookingID:       fmt.Sprintf("BOOK-%06d", len(s.bookings)+1),
		FlightID:        flight.FlightID,
		PassengerName:   passengerName,
		TicketCount:     ticketCount,
		TotalPriceCents: ticketCount * flight.PriceCents,
	}
	s.bookings = append(s.bookings, booking)

	return booking, nil
}

func seededFlights() map[string]*Flight {
	flights := []Flight{
		{FlightID: "CIR100", Carrier: "Circle Air", Source: "SFO", Destination: "LAX", Time: mustTime("2026-05-26T08:00:00-07:00"), TicketCount: 5, PriceCents: 12900},
		{FlightID: "CIR101", Carrier: "Circle Air", Source: "SFO", Destination: "LAX", Time: mustTime("2026-05-26T12:30:00-07:00"), TicketCount: 2, PriceCents: 9900},
		{FlightID: "CIR102", Carrier: "Pacific Jet", Source: "SFO", Destination: "LAX", Time: mustTime("2026-05-26T18:45:00-07:00"), TicketCount: 8, PriceCents: 15900},
		{FlightID: "CIR200", Carrier: "Circle Air", Source: "JFK", Destination: "BOS", Time: mustTime("2026-05-26T09:15:00-04:00"), TicketCount: 3, PriceCents: 14900},
		{FlightID: "CIR201", Carrier: "Atlantic Shuttle", Source: "JFK", Destination: "BOS", Time: mustTime("2026-05-26T16:00:00-04:00"), TicketCount: 6, PriceCents: 13500},
		{FlightID: "CIR300", Carrier: "Cascade Air", Source: "SFO", Destination: "SEA", Time: mustTime("2026-05-26T15:45:00-07:00"), TicketCount: 1, PriceCents: 11900},
		{FlightID: "CIR301", Carrier: "Cascade Air", Source: "SEA", Destination: "SFO", Time: mustTime("2026-05-27T07:10:00-07:00"), TicketCount: 4, PriceCents: 12500},
		{FlightID: "CIR400", Carrier: "Circle Air", Source: "LAX", Destination: "SFO", Time: mustTime("2026-05-27T17:20:00-07:00"), TicketCount: 0, PriceCents: 10900},
		{FlightID: "CIR500", Carrier: "Mountain Express", Source: "DEN", Destination: "PHX", Time: mustTime("2026-05-28T10:25:00-06:00"), TicketCount: 7, PriceCents: 14250},
		{FlightID: "CIR600", Carrier: "Lone Star Air", Source: "AUS", Destination: "ORD", Time: mustTime("2026-05-28T13:40:00-05:00"), TicketCount: 9, PriceCents: 17600},
	}

	byID := make(map[string]*Flight, len(flights))
	for i := range flights {
		byID[flights[i].FlightID] = &flights[i]
	}
	return byID
}

func mustTime(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func sameDate(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
