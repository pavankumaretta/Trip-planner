package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/pavankumaretta/trip-planner/backend/internal/model"
	"github.com/pavankumaretta/trip-planner/backend/internal/places"
	"github.com/pavankumaretta/trip-planner/backend/internal/planner"
	"github.com/pavankumaretta/trip-planner/backend/internal/store"
)

type Handler struct {
	store  store.Store
	places places.Provider
}

func NewHandler(s store.Store, p places.Provider) *Handler {
	return &Handler{store: s, places: p}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /api/itineraries", h.createItinerary)
	mux.HandleFunc("GET /api/itineraries/{id}", h.getItinerary)
	return logging(mux)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "trip-planner-api"})
}

func (h *Handler) createItinerary(w http.ResponseWriter, r *http.Request) {
	var req model.GenerateRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	req.Destination = strings.TrimSpace(req.Destination)
	if req.Destination == "" || req.Days < 1 || req.Days > 7 {
		writeError(w, http.StatusBadRequest, "destination is required and days must be between 1 and 7")
		return
	}
	if len(req.Interests) == 0 {
		req.Interests = []string{"landmarks", "local food"}
	}

	limit := req.Days * 4
	found, err := h.places.Search(r.Context(), req.Destination, req.Interests, limit)
	if err != nil {
		log.Printf("places lookup failed: %v", err)
		writeError(w, http.StatusBadGateway, "unable to retrieve places")
		return
	}
	itinerary := planner.Build(req, found)
	if err := h.store.Save(r.Context(), itinerary); err != nil {
		log.Printf("save itinerary failed: %v", err)
		writeError(w, http.StatusInternalServerError, "unable to save itinerary")
		return
	}
	writeJSON(w, http.StatusCreated, itinerary)
}

func (h *Handler) getItinerary(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	itinerary, err := h.store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "itinerary not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to retrieve itinerary")
		return
	}
	writeJSON(w, http.StatusOK, itinerary)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}

func WithCORS(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
