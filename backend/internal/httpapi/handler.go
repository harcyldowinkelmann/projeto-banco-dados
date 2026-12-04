package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type Handler struct {
	db     *sql.DB
	logger *slog.Logger
}

type Overview struct {
	UBS           int64     `json:"ubs"`
	Supplies      int64     `json:"supplies"`
	Lots          int64     `json:"lots"`
	Dispensations int64     `json:"dispensations"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func New(db *sql.DB, logger *slog.Logger, origin string) http.Handler {
	h := Handler{db: db, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/overview", h.overview)
	mux.HandleFunc("GET /api/options/{resource}", h.options)
	mux.HandleFunc("GET /api/{resource}", h.list)
	mux.HandleFunc("GET /api/{resource}/{id}", h.detail)
	mux.HandleFunc("POST /api/{resource}", h.create)
	mux.HandleFunc("POST /api/dispensacoes", h.createDispensation)
	mux.HandleFunc("PUT /api/{resource}/{id}", h.update)
	mux.HandleFunc("DELETE /api/{resource}/{id}", h.remove)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Add("Vary", "Origin")
		if requestOrigin := r.Header.Get("Origin"); requestOrigin != "" {
			if requestOrigin != origin {
				respond(w, http.StatusForbidden, map[string]string{"error": "Origem não permitida."})
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (h Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := h.db.PingContext(ctx); err != nil {
		h.logger.Error("verificar conexão com o banco", "error", err)
		respond(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "database": "disconnected"})
		return
	}
	respond(w, http.StatusOK, map[string]string{"status": "ok", "database": "connected"})
}

func (h Handler) overview(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var data Overview
	err := h.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM UBS),
			(SELECT COUNT(*) FROM SUPRIMENTO),
			(SELECT COUNT(*) FROM LOTE),
			(SELECT COUNT(*) FROM DISPENSACAO)
	`).Scan(&data.UBS, &data.Supplies, &data.Lots, &data.Dispensations)
	if err != nil {
		h.logger.Error("consultar visão geral", "error", err)
		respond(w, http.StatusServiceUnavailable, map[string]string{"error": "Não foi possível consultar os dados."})
		return
	}
	data.UpdatedAt = time.Now().UTC()
	respond(w, http.StatusOK, data)
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("enviar resposta JSON", "error", err)
	}
}
