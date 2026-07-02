// Package postgis is the outbound adapter that implements the
// ports.DAQRepository driven port on top of PostgreSQL + PostGIS.
package postgis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/osechet/monitor/internal/core/domain"
	"github.com/osechet/monitor/internal/core/ports"
)

// Repository is a PostGIS-backed implementation of ports.DAQRepository.
type Repository struct {
	pool *pgxpool.Pool
}

// New creates a Repository backed by the given connection pool. The
// caller owns the pool's lifecycle (including closing it on shutdown).
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

var _ ports.DAQRepository = (*Repository)(nil)

func (r *Repository) UpsertDAQ(ctx context.Context, daq domain.DAQ) error {
	const q = `
		INSERT INTO daqs (id, type, position, last_seen)
		VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5)
		ON CONFLICT (id) DO UPDATE SET
			type      = EXCLUDED.type,
			position  = EXCLUDED.position,
			last_seen = EXCLUDED.last_seen
		WHERE daqs.last_seen <= EXCLUDED.last_seen`

	_, err := r.pool.Exec(ctx, q, daq.ID, string(daq.Type), daq.Position.Lon, daq.Position.Lat, daq.LastSeen)
	if err != nil {
		return fmt.Errorf("upsert daq: %w", err)
	}
	return nil
}

func (r *Repository) SaveReading(ctx context.Context, reading domain.Reading) error {
	data, err := json.Marshal(reading.Data)
	if err != nil {
		return fmt.Errorf("save reading: marshal data: %w", err)
	}

	const q = `
		INSERT INTO readings (daq_id, type, position, timestamp, data)
		VALUES ($1, $2, ST_SetSRID(ST_MakePoint($3, $4), 4326)::geography, $5, $6)`

	_, err = r.pool.Exec(ctx, q,
		reading.DAQID, string(reading.Type),
		reading.Position.Lon, reading.Position.Lat,
		reading.Timestamp, data,
	)
	if err != nil {
		return fmt.Errorf("save reading: %w", err)
	}
	return nil
}

func (r *Repository) GetDAQ(ctx context.Context, id string) (domain.DAQ, error) {
	const q = `
		SELECT id, type, ST_Y(position::geometry), ST_X(position::geometry), last_seen
		FROM daqs
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, q, id)
	daq, err := scanDAQ(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.DAQ{}, fmt.Errorf("get daq %q: %w", id, ports.ErrNotFound)
		}
		return domain.DAQ{}, fmt.Errorf("get daq %q: %w", id, err)
	}
	return daq, nil
}

func (r *Repository) ListDAQs(ctx context.Context) ([]domain.DAQ, error) {
	const q = `
		SELECT id, type, ST_Y(position::geometry), ST_X(position::geometry), last_seen
		FROM daqs
		ORDER BY id`

	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list daqs: %w", err)
	}
	defer rows.Close()

	var daqs []domain.DAQ
	for rows.Next() {
		daq, err := scanDAQ(rows)
		if err != nil {
			return nil, fmt.Errorf("list daqs: %w", err)
		}
		daqs = append(daqs, daq)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list daqs: %w", err)
	}
	return daqs, nil
}

func (r *Repository) ListReadings(ctx context.Context, daqID string, filter ports.ReadingFilter) ([]domain.Reading, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 100
	}

	const q = `
		SELECT daq_id, type, ST_Y(position::geometry), ST_X(position::geometry), timestamp, data
		FROM readings
		WHERE daq_id = $1
			AND ($2::timestamptz IS NULL OR timestamp >= $2)
			AND ($3::timestamptz IS NULL OR timestamp <= $3)
		ORDER BY timestamp DESC
		LIMIT $4`

	since := nullableTime(filter.Since)
	until := nullableTime(filter.Until)

	rows, err := r.pool.Query(ctx, q, daqID, since, until, limit)
	if err != nil {
		return nil, fmt.Errorf("list readings for daq %q: %w", daqID, err)
	}
	defer rows.Close()

	var readings []domain.Reading
	for rows.Next() {
		var (
			reading domain.Reading
			data    []byte
		)
		if err := rows.Scan(&reading.DAQID, &reading.Type, &reading.Position.Lat, &reading.Position.Lon, &reading.Timestamp, &data); err != nil {
			return nil, fmt.Errorf("list readings for daq %q: %w", daqID, err)
		}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &reading.Data); err != nil {
				return nil, fmt.Errorf("list readings for daq %q: unmarshal data: %w", daqID, err)
			}
		}
		readings = append(readings, reading)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list readings for daq %q: %w", daqID, err)
	}
	return readings, nil
}

// rowScanner is satisfied by both pgx.Row and pgx.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanDAQ(row rowScanner) (domain.DAQ, error) {
	var daq domain.DAQ
	err := row.Scan(&daq.ID, &daq.Type, &daq.Position.Lat, &daq.Position.Lon, &daq.LastSeen)
	return daq, err
}

func nullableTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}
