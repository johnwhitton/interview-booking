package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-pg/pg/v10"
)

var (
	errFlightNotFound    = errors.New("flight not found")
	errInsufficientSeats = errors.New("not enough tickets remaining")
)

type Flight struct {
	tableName     struct{}  `pg:"flights"`
	ID            int64     `pg:"id"`
	FlightID      string    `pg:"flight_id"`
	Source        string    `pg:"source"`
	Destination   string    `pg:"destination"`
	DepartureDate time.Time `pg:"departure_date"`
	DepartureTime time.Time `pg:"departure_time"`
	PriceCents    int       `pg:"price_cents"`
	TicketCount   int       `pg:"ticket_count"`
	CreatedAt     time.Time `pg:"created_at"`
	UpdatedAt     time.Time `pg:"updated_at"`
}

type Booking struct {
	tableName       struct{}  `pg:"bookings"`
	ID              int64     `pg:"id"`
	BookingID       string    `pg:"booking_id"`
	FlightID        string    `pg:"flight_id"`
	PassengerName   string    `pg:"passenger_name"`
	TicketCount     int       `pg:"ticket_count"`
	TotalPriceCents int       `pg:"total_price_cents"`
	CreatedAt       time.Time `pg:"created_at"`
}

type FlightResponse struct {
	FlightID      string `json:"flight_id"`
	Source        string `json:"source"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
	DepartureTime string `json:"departure_time"`
	PriceCents    int    `json:"price_cents"`
	TicketCount   int    `json:"ticket_count"`
}

type BookingRequest struct {
	PassengerName string `json:"passenger_name"`
	TicketCount   int    `json:"ticket_count"`
}

type BookingResponse struct {
	BookingID        string `json:"booking_id"`
	FlightID         string `json:"flight_id"`
	PassengerName    string `json:"passenger_name"`
	TicketCount      int    `json:"ticket_count"`
	RemainingTickets int    `json:"remaining_tickets"`
	TotalPriceCents  int    `json:"total_price_cents"`
}

type Server struct {
	db *pg.DB
}

func main() {
	db := pg.Connect(&pg.Options{
		Addr:     getenv("DB_ADDR", "localhost:5434"),
		User:     getenv("DB_USER", "booking"),
		Password: getenv("DB_PASSWORD", "booking"),
		Database: getenv("DB_NAME", "booking"),
	})
	defer db.Close()

	if err := waitForDB(db, 30*time.Second); err != nil {
		log.Fatalf("database is not ready: %v", err)
	}
	if err := runSQLDir(db, "migrations"); err != nil {
		log.Fatalf("running migrations: %v", err)
	}
	if err := runSQLDir(db, "seeds"); err != nil {
		log.Fatalf("running seeds: %v", err)
	}

	server := &Server{db: db}
	router := gin.Default()
	router.GET("/health", server.health)
	router.GET("/flights/:flight_id", server.getFlight)
	router.POST("/flights/:flight_id/book", server.bookFlight)

	apiAddr := getenv("API_ADDR", ":8081")
	log.Printf("listening on %s", apiAddr)
	if err := router.Run(apiAddr); err != nil {
		log.Fatalf("starting API server: %v", err)
	}
}

func (s *Server) health(c *gin.Context) {
	if _, err := s.db.Exec("SELECT 1"); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Server) getFlight(c *gin.Context) {
	flightID := c.Param("flight_id")

	var flight Flight
	err := s.db.Model(&flight).
		Where("flight_id = ?", flightID).
		Select()
	if err == pg.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "flight not found"})
		return
	}
	if err != nil {
		log.Printf("query flight %q: %v", flightID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query flight"})
		return
	}

	c.JSON(http.StatusOK, flightToResponse(flight))
}

func (s *Server) bookFlight(c *gin.Context) {
	flightID := c.Param("flight_id")

	var req BookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON request body"})
		return
	}

	req.PassengerName = strings.TrimSpace(req.PassengerName)
	if req.PassengerName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "passenger_name is required"})
		return
	}
	if req.TicketCount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ticket_count must be greater than zero"})
		return
	}

	var response BookingResponse
	err := s.db.RunInTransaction(c.Request.Context(), func(tx *pg.Tx) error {
		var flight Flight
		_, err := tx.QueryOne(&flight, `
			SELECT id, flight_id, source, destination, departure_date, departure_time, price_cents, ticket_count, created_at, updated_at
			FROM flights
			WHERE flight_id = ?
			FOR UPDATE
		`, flightID)
		if err == pg.ErrNoRows {
			return errFlightNotFound
		}
		if err != nil {
			return err
		}

		if flight.TicketCount < req.TicketCount {
			return errInsufficientSeats
		}

		remainingTickets := flight.TicketCount - req.TicketCount
		if _, err := tx.Exec(
			"UPDATE flights SET ticket_count = ?, updated_at = NOW() WHERE id = ?",
			remainingTickets,
			flight.ID,
		); err != nil {
			return err
		}

		bookingID, err := newBookingID()
		if err != nil {
			return err
		}

		booking := &Booking{
			BookingID:       bookingID,
			FlightID:        flight.FlightID,
			PassengerName:   req.PassengerName,
			TicketCount:     req.TicketCount,
			TotalPriceCents: req.TicketCount * flight.PriceCents,
		}
		_, err = tx.QueryOne(booking, `
			INSERT INTO bookings (booking_id, flight_id, passenger_name, ticket_count, total_price_cents)
			VALUES (?, ?, ?, ?, ?)
			RETURNING id, booking_id, flight_id, passenger_name, ticket_count, total_price_cents, created_at
		`, booking.BookingID, booking.FlightID, booking.PassengerName, booking.TicketCount, booking.TotalPriceCents)
		if err != nil {
			return err
		}

		response = BookingResponse{
			BookingID:        booking.BookingID,
			FlightID:         booking.FlightID,
			PassengerName:    booking.PassengerName,
			TicketCount:      booking.TicketCount,
			RemainingTickets: remainingTickets,
			TotalPriceCents:  booking.TotalPriceCents,
		}
		return nil
	})

	switch {
	case errors.Is(err, errFlightNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "flight not found"})
	case errors.Is(err, errInsufficientSeats):
		c.JSON(http.StatusConflict, gin.H{"error": "not enough tickets remaining"})
	case err != nil:
		log.Printf("book flight %q: %v", flightID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "booking failed"})
	default:
		c.JSON(http.StatusCreated, response)
	}
}

func flightToResponse(flight Flight) FlightResponse {
	return FlightResponse{
		FlightID:      flight.FlightID,
		Source:        flight.Source,
		Destination:   flight.Destination,
		DepartureDate: flight.DepartureDate.Format("2006-01-02"),
		DepartureTime: flight.DepartureTime.Format(time.RFC3339),
		PriceCents:    flight.PriceCents,
		TicketCount:   flight.TicketCount,
	}
}

func newBookingID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "book_" + hex.EncodeToString(bytes), nil
}

func waitForDB(db *pg.DB, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		if _, err := db.Exec("SELECT 1"); err == nil {
			return nil
		} else {
			lastErr = err
		}
		time.Sleep(500 * time.Millisecond)
	}
	return lastErr
}

func runSQLDir(db *pg.DB, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(files)

	for _, file := range files {
		if err := runSQLFile(db, file); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

func runSQLFile(db *pg.DB, file string) error {
	contents, err := os.ReadFile(file)
	if err != nil {
		return err
	}

	for _, statement := range strings.Split(string(contents), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}
	return nil
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
