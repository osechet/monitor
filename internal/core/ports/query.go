package ports

import (
	"context"

	"github.com/osechet/monitor/internal/core/domain"
)

// DAQQueryPort is the driving ("primary") port used by inbound adapters
// to read DAQ state and history from the core, typically to display it on
// a UI or dashboard.
type DAQQueryPort interface {
	// GetDAQ returns the current known state of a single DAQ.
	GetDAQ(ctx context.Context, id string) (domain.DAQ, error)

	// ListDAQs returns the current known state of every DAQ.
	ListDAQs(ctx context.Context) ([]domain.DAQ, error)

	// GetReadingHistory returns the reading history of a DAQ.
	GetReadingHistory(ctx context.Context, daqID string, filter ReadingFilter) ([]domain.Reading, error)
}
