package handlers

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/NodePulse/tapsell-api/internal/middleware"
)

type listing struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       string `json:"price"`
	City        string `json:"city"`
	CreatedAt   string `json:"createdAt"`
}

type ListingHandler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewListingHandler(db *sql.DB, logger *slog.Logger) *ListingHandler {
	return &ListingHandler{
		db:     db,
		logger: logger,
	}
}

func (lh ListingHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := lh.db.QueryContext(ctx,
		`SELECT id, title, description, price, city, created_at FROM listings ORDER BY created_at DESC LIMIT 100`)

	if err != nil {
		lh.logger.ErrorContext(ctx, "failed to query listings", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	defer rows.Close()
	var listings []listing

	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.Id, &l.Title, &l.Description, &l.Price, &l.City, &l.CreatedAt); err != nil {
			lh.logger.ErrorContext(ctx, "failed to scan listing row", "err", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		listings = append(listings, l)
	}

	if err := rows.Err(); err != nil {
		lh.logger.ErrorContext(ctx, "failed to iterate listing rows", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(listings); err != nil {
		lh.logger.ErrorContext(ctx, "failed to encode listings response", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	lh.logger.InfoContext(ctx, "listings fetched", "count", len(listings))
	// }
}

func (lh ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestId := middleware.RequestIdFromContext(ctx)
	id := r.PathValue("id")

	lh.logger.DebugContext(ctx, "deleting listing", "listing_id", id, "request_id", requestId)

	_, err := lh.db.ExecContext(ctx, `
		DELETE FROM listing WHERE id = $1`, id)
	if err != nil {
		lh.logger.ErrorContext(ctx, "failed to delete listing", "listing_id", id, "request_id", requestId, "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	lh.logger.InfoContext(ctx, "listing deleted", "listing_id", id, "request_id", requestId)
	w.WriteHeader(http.StatusNoContent)
	// w.Write([]byte(id))
}
