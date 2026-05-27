package main

import (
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

type FlightResponse struct {
	FlightID      string `json:"flight_id"`
	Source        string `json:"source"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departure_date"`
	DepartureTime string `json:"departure_time"`
	PriceCents    int    `json:"price_cents"`
	TicketCount   int    `json:"ticket_count"`
}

type Server struct {
	db *pg.DB
}

func main() {
	db := pg.Connect(&pg.Options{
		Addr:     getenv("DB_ADDR", "localhost:5433"),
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

	apiAddr := getenv("API_ADDR", ":8080")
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
