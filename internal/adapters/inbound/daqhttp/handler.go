// Package daqhttp is the inbound adapter through which DAQs push
// readings into the system over HTTP. It drives the core exclusively
// through ports.DAQIngestionPort.
package daqhttp

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/osechet/monitor/internal/core/domain"
	"github.com/osechet/monitor/internal/core/ports"
)

// Handler exposes an HTTP endpoint DAQs can push readings to.
type Handler struct {
	ingest ports.DAQIngestionPort
	log    *slog.Logger
}

// NewHandler builds a Handler driving the given ingestion port.
func NewHandler(ingest ports.DAQIngestionPort, log *slog.Logger) *Handler {
	return &Handler{ingest: ingest, log: log}
}

// Register wires the handler's routes onto mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /daqs/{id}/readings", h.postReading)
}

// readingRequest is the wire format DAQs send. Position and lastSeen are
// mandatory for every DAQ type; data carries whatever type-specific
// measurements the device reports.
type readingRequest struct {
	Type     string         `json:"type"`
	Lat      float64        `json:"lat"`
	Lon      float64        `json:"lon"`
	LastSeen *time.Time     `json:"lastSeen,omitempty"`
	Data     map[string]any `json:"data"`
}

func (h *Handler) postReading(w http.ResponseWriter, r *http.Request) {
	daqID := r.PathValue("id")

	var req readingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	timestamp := time.Now().UTC()
	if req.LastSeen != nil {
		timestamp = *req.LastSeen
	}

	reading := domain.Reading{
		DAQID:     daqID,
		Type:      domain.DAQType(req.Type),
		Position:  domain.Position{Lat: req.Lat, Lon: req.Lon},
		Timestamp: timestamp,
		Data:      req.Data,
	}

	if err := h.ingest.IngestReading(r.Context(), reading); err != nil {
		h.log.Error("ingest reading failed", "daq_id", daqID, "error", err)
		http.Error(w, "failed to ingest reading", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}
