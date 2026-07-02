// Package uihttp is the inbound adapter that exposes DAQ state and
// history over HTTP for a UI/dashboard to consume. It drives the core
// exclusively through ports.DAQQueryPort.
package uihttp

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/osechet/monitor/internal/core/domain"
	"github.com/osechet/monitor/internal/core/ports"
)

// Handler exposes read-only HTTP endpoints for a UI to query DAQ state
// and reading history.
type Handler struct {
	query ports.DAQQueryPort
	log   *slog.Logger
}

// NewHandler builds a Handler driving the given query port.
func NewHandler(query ports.DAQQueryPort, log *slog.Logger) *Handler {
	return &Handler{query: query, log: log}
}

// Register wires the handler's routes onto mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /daqs", h.listDAQs)
	mux.HandleFunc("GET /daqs/{id}", h.getDAQ)
	mux.HandleFunc("GET /daqs/{id}/readings", h.getReadingHistory)
}

func (h *Handler) listDAQs(w http.ResponseWriter, r *http.Request) {
	daqs, err := h.query.ListDAQs(r.Context())
	if err != nil {
		h.log.Error("list daqs failed", "error", err)
		http.Error(w, "failed to list daqs", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, toDAQResponses(daqs))
}

func (h *Handler) getDAQ(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	daq, err := h.query.GetDAQ(r.Context(), id)
	if err != nil {
		if errors.Is(err, ports.ErrNotFound) {
			http.Error(w, "daq not found", http.StatusNotFound)
			return
		}
		h.log.Error("get daq failed", "daq_id", id, "error", err)
		http.Error(w, "failed to get daq", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, toDAQResponse(daq))
}

func (h *Handler) getReadingHistory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	filter := ports.ReadingFilter{}
	if since := r.URL.Query().Get("since"); since != "" {
		t, err := time.Parse(time.RFC3339, since)
		if err != nil {
			http.Error(w, "invalid since: "+err.Error(), http.StatusBadRequest)
			return
		}
		filter.Since = t
	}
	if until := r.URL.Query().Get("until"); until != "" {
		t, err := time.Parse(time.RFC3339, until)
		if err != nil {
			http.Error(w, "invalid until: "+err.Error(), http.StatusBadRequest)
			return
		}
		filter.Until = t
	}

	readings, err := h.query.GetReadingHistory(r.Context(), id, filter)
	if err != nil {
		h.log.Error("get reading history failed", "daq_id", id, "error", err)
		http.Error(w, "failed to get reading history", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, toReadingResponses(readings))
}

// Wire-format response types, kept separate from the domain model so the
// two are free to evolve independently.

type daqResponse struct {
	ID       string    `json:"id"`
	Type     string    `json:"type"`
	Lat      float64   `json:"lat"`
	Lon      float64   `json:"lon"`
	LastSeen time.Time `json:"lastSeen"`
}

type readingResponse struct {
	DAQID     string         `json:"daqId"`
	Type      string         `json:"type"`
	Lat       float64        `json:"lat"`
	Lon       float64        `json:"lon"`
	Timestamp time.Time      `json:"timestamp"`
	Data      map[string]any `json:"data"`
}

func toDAQResponse(d domain.DAQ) daqResponse {
	return daqResponse{
		ID:       d.ID,
		Type:     string(d.Type),
		Lat:      d.Position.Lat,
		Lon:      d.Position.Lon,
		LastSeen: d.LastSeen,
	}
}

func toDAQResponses(daqs []domain.DAQ) []daqResponse {
	out := make([]daqResponse, len(daqs))
	for i, d := range daqs {
		out[i] = toDAQResponse(d)
	}
	return out
}

func toReadingResponses(readings []domain.Reading) []readingResponse {
	out := make([]readingResponse, len(readings))
	for i, rd := range readings {
		out[i] = readingResponse{
			DAQID:     rd.DAQID,
			Type:      string(rd.Type),
			Lat:       rd.Position.Lat,
			Lon:       rd.Position.Lon,
			Timestamp: rd.Timestamp,
			Data:      rd.Data,
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
