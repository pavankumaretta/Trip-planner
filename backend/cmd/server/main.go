package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pavankumaretta/trip-planner/backend/internal/config"
	apihttp "github.com/pavankumaretta/trip-planner/backend/internal/httpapi"
	"github.com/pavankumaretta/trip-planner/backend/internal/places"
	"github.com/pavankumaretta/trip-planner/backend/internal/store"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	itineraryStore, err := store.New(ctx, cfg)
	if err != nil {
		log.Fatalf("initialize storage: %v", err)
	}

	placesProvider := places.New(cfg.GooglePlacesAPIKey)
	handler := apihttp.NewHandler(itineraryStore, placesProvider)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           apihttp.WithCORS(handler.Routes(), cfg.AllowedOrigin),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("trip planner API listening on http://localhost:%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
