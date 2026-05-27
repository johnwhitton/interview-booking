INSERT INTO flights (
  flight_id,
  source,
  destination,
  departure_date,
  departure_time,
  price_cents,
  ticket_count
) VALUES
  ('CIR100', 'SFO', 'LAX', '2026-05-26', '2026-05-26 08:00:00-07', 12900, 5),
  ('CIR101', 'SFO', 'LAX', '2026-05-26', '2026-05-26 12:30:00-07', 9900, 2),
  ('CIR200', 'JFK', 'BOS', '2026-05-26', '2026-05-26 09:15:00-04', 14900, 3),
  ('CIR300', 'SFO', 'SEA', '2026-05-26', '2026-05-26 15:45:00-07', 11900, 1),
  ('CIR400', 'LAX', 'SFO', '2026-05-27', '2026-05-27 17:20:00-07', 10900, 0)
ON CONFLICT (flight_id) DO UPDATE SET
  source = EXCLUDED.source,
  destination = EXCLUDED.destination,
  departure_date = EXCLUDED.departure_date,
  departure_time = EXCLUDED.departure_time,
  price_cents = EXCLUDED.price_cents,
  ticket_count = EXCLUDED.ticket_count,
  updated_at = NOW();
