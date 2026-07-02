// Package services contains the core use-case implementations. Services
// implement the driving ports and depend only on driven ports (never on
// adapters), which keeps the core isolated from any transport or storage
// technology.
package services

import (
	"context"
	"fmt"

	"github.com/osechet/monitor/internal/core/domain"
	"github.com/osechet/monitor/internal/core/ports"
)

// DAQService implements both the ingestion port (used by DAQ-facing
// adapters) and the query port (used by UI-facing adapters). It depends
// on the DAQRepository driven port to persist and retrieve data.
type DAQService struct {
	repo ports.DAQRepository
}

// NewDAQService wires a DAQService to the given repository.
func NewDAQService(repo ports.DAQRepository) *DAQService {
	return &DAQService{repo: repo}
}

var _ ports.DAQIngestionPort = (*DAQService)(nil)
var _ ports.DAQQueryPort = (*DAQService)(nil)

// IngestReading stores a new reading and refreshes the DAQ's current state.
func (s *DAQService) IngestReading(ctx context.Context, reading domain.Reading) error {
	if reading.DAQID == "" {
		return fmt.Errorf("ingest reading: daq id is required")
	}
	if reading.Timestamp.IsZero() {
		return fmt.Errorf("ingest reading: timestamp is required")
	}

	if err := s.repo.SaveReading(ctx, reading); err != nil {
		return fmt.Errorf("ingest reading: save reading: %w", err)
	}

	daq := domain.DAQ{
		ID:       reading.DAQID,
		Type:     reading.Type,
		Position: reading.Position,
		LastSeen: reading.Timestamp,
	}
	if err := s.repo.UpsertDAQ(ctx, daq); err != nil {
		return fmt.Errorf("ingest reading: upsert daq: %w", err)
	}

	return nil
}

// GetDAQ returns the current known state of a single DAQ.
func (s *DAQService) GetDAQ(ctx context.Context, id string) (domain.DAQ, error) {
	daq, err := s.repo.GetDAQ(ctx, id)
	if err != nil {
		return domain.DAQ{}, fmt.Errorf("get daq: %w", err)
	}
	return daq, nil
}

// ListDAQs returns the current known state of every DAQ.
func (s *DAQService) ListDAQs(ctx context.Context) ([]domain.DAQ, error) {
	daqs, err := s.repo.ListDAQs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list daqs: %w", err)
	}
	return daqs, nil
}

// GetReadingHistory returns the reading history of a DAQ.
func (s *DAQService) GetReadingHistory(ctx context.Context, daqID string, filter ports.ReadingFilter) ([]domain.Reading, error) {
	readings, err := s.repo.ListReadings(ctx, daqID, filter)
	if err != nil {
		return nil, fmt.Errorf("get reading history: %w", err)
	}
	return readings, nil
}
