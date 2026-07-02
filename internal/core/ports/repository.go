package ports

import (
	"context"
	"errors"
	"time"

	"github.com/osechet/monitor/internal/core/domain"
)

// ErrNotFound is returned by DAQRepository when a requested DAQ does not
// exist.
var ErrNotFound = errors.New("daq not found")

// ReadingFilter narrows down a history query. A zero value means "no
// restriction" for that field.
type ReadingFilter struct {
	Since time.Time
	Until time.Time
	Limit int
}

// DAQRepository is the driven ("secondary") port used by the core to
// persist and retrieve DAQ state and readings. It is implemented by an
// outbound adapter (e.g. a PostGIS repository) and consumed by the core
// services — the core never depends on the storage technology directly.
type DAQRepository interface {
	// UpsertDAQ creates or updates the current known state of a DAQ
	// (position, type, last seen).
	UpsertDAQ(ctx context.Context, daq domain.DAQ) error

	// SaveReading appends a new reading to the history of a DAQ.
	SaveReading(ctx context.Context, reading domain.Reading) error

	// GetDAQ returns the current known state of a single DAQ.
	GetDAQ(ctx context.Context, id string) (domain.DAQ, error)

	// ListDAQs returns the current known state of every DAQ.
	ListDAQs(ctx context.Context) ([]domain.DAQ, error)

	// ListReadings returns the reading history of a DAQ, most recent first.
	ListReadings(ctx context.Context, daqID string, filter ReadingFilter) ([]domain.Reading, error)
}
