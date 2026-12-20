package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type healthHandler struct {
	pool      *pgxpool.Pool
	startedAt time.Time
	version   string
}

type healthResponse struct {
	Status    string `json:"status"`
	Database  string `json:"database"`
	Version   string `json:"version"`
	UptimeSec int64  `json:"uptime_sec"`
}

func newHealthHandler(pool *pgxpool.Pool, version string) *healthHandler {
	return &healthHandler{
		pool:      pool,
		startedAt: time.Now(),
		version:   version,
	}
}

type livezResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	UptimeSec int64  `json:"uptime_sec"`
}

// livez serves GET /livez. The process is up; the database is not checked.
// The image HEALTHCHECK calls this path.
func (h *healthHandler) livez(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(livezResponse{
		Status:    "ok",
		Version:   h.version,
		UptimeSec: int64(time.Since(h.startedAt).Seconds()),
	})
}

type readyzResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

// readyz serves GET /readyz. It answers 200 only when the database responds.
func (h *healthHandler) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	if h.pool == nil {
		dbStatus = "not_configured"
	} else if err := h.pool.Ping(ctx); err != nil {
		dbStatus = "down"
	}

	resp := readyzResponse{Status: "ready", Database: dbStatus}
	status := http.StatusOK
	if dbStatus != "ok" {
		resp.Status = "not_ready"
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *healthHandler) get(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	if h.pool != nil {
		if err := h.pool.Ping(ctx); err != nil {
			dbStatus = "down"
		}
	} else {
		dbStatus = "not_configured"
	}

	overall := "ok"
	if dbStatus == "down" {
		overall = "degraded"
	}

	resp := healthResponse{
		Status:    overall,
		Database:  dbStatus,
		Version:   h.version,
		UptimeSec: int64(time.Since(h.startedAt).Seconds()),
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if overall != "ok" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	_ = json.NewEncoder(w).Encode(resp)
}
