package ports

import (
	"context"

	"github.com/osechet/monitor/internal/core/domain"
)

// DAQIngestionPort is the driving ("primary") port used by inbound
// adapters to feed new information coming from DAQs into the core. A DAQ
// can be a weather station, a water level sensor, an air quality sensor,
// etc. — each reading carries its own type-specific payload alongside the
// common attributes (id, position, timestamp).
type DAQIngestionPort interface {
	// IngestReading records a new reading from a DAQ. Implementations are
	// expected to also update the DAQ's current state (position, last
	// seen) from the reading.
	IngestReading(ctx context.Context, reading domain.Reading) error
}
