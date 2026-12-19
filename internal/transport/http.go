package transport

import (
	"encoding/json"
	"errors"
	"go-bid/internal/application"
	"go-bid/internal/domain"
	"io"
	"net/http"
	"time"
)

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return false
	}
	return true
}
func respond(w http.ResponseWriter, status int, value any, err error) {
	if err != nil {
		switch {
		case errors.Is(err, application.ErrMissing):
			status = http.StatusNotFound
		case errors.Is(err, domain.ErrInvalid):
			status = http.StatusBadRequest
		case errors.Is(err, domain.ErrOwner):
			status = http.StatusForbidden
		case errors.Is(err, domain.ErrPrice), errors.Is(err, domain.ErrClosed), errors.Is(err, application.ErrExists):
			status = http.StatusConflict
		default:
			http.Error(w, "service error", http.StatusInternalServerError)
			return
		}
		value = map[string]string{"error": err.Error()}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if value != nil {
		json.NewEncoder(w).Encode(value)
	}
}
func Routes(s application.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auctions", func(w http.ResponseWriter, r *http.Request) {
		var data struct {
			Seller   string    `json:"seller"`
			Title    string    `json:"title"`
			Minimum  int64     `json:"minimum_cents"`
			Deadline time.Time `json:"deadline"`
		}
		if !decode(w, r, &data) {
			return
		}
		auction, err := s.List(data.Seller, data.Title, data.Minimum, data.Deadline)
		if err == nil {
			w.Header().Set("Location", "/auctions/"+auction.ID)
		}
		respond(w, http.StatusCreated, auction, err)
	})
	mux.HandleFunc("GET /auctions/{id}", func(w http.ResponseWriter, r *http.Request) {
		auction, err := s.Lookup(r.PathValue("id"))
		respond(w, http.StatusOK, auction, err)
	})
	mux.HandleFunc("POST /auctions/{id}/bids", func(w http.ResponseWriter, r *http.Request) {
		var data struct {
			Bidder string `json:"bidder"`
			Cents  int64  `json:"cents"`
		}
		if !decode(w, r, &data) {
			return
		}
		respond(w, http.StatusNoContent, nil, s.Bid(r.PathValue("id"), data.Bidder, data.Cents))
	})
	return mux
}
