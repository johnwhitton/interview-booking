#!/usr/bin/env sh
set -eu

BASE_URL="${BASE_URL:-http://localhost:8081}"
FLIGHT_ID="${FLIGHT_ID:-CIR300}"
REQUESTS="${REQUESTS:-5}"
export BASE_URL FLIGHT_ID

echo "Sending ${REQUESTS} concurrent booking requests to ${BASE_URL}/flights/${FLIGHT_ID}/book"

seq 1 "${REQUESTS}" | xargs -P"${REQUESTS}" -I{} sh -c '
  curl -s -o "/tmp/circle-booking-${1}.json" -w "%{http_code}\n" \
    -X POST "${BASE_URL}/flights/${FLIGHT_ID}/book" \
    -H "Content-Type: application/json" \
    -d "{\"passenger_name\":\"Concurrent Tester ${1}\",\"ticket_count\":1}"
' sh {}

echo
echo "Final inventory:"
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT flight_id, ticket_count FROM flights WHERE flight_id = '${FLIGHT_ID}';"

echo
echo "Booking count:"
docker compose exec -T postgres psql -U booking -d booking \
  -c "SELECT COUNT(*) AS bookings, COALESCE(SUM(ticket_count), 0) AS booked_tickets FROM bookings WHERE flight_id = '${FLIGHT_ID}';"
