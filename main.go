package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/raghav-anand/briefcase-internal/db"
	"github.com/raghav-anand/briefcase-internal/storage"
	"github.com/raghav-anand/briefcase-api/middleware"
	"github.com/raghav-anand/briefcase-api/routes"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	port := getEnv("PORT", "8080")
	gcpProject := mustEnv("GCP_PROJECT_ID")
	oauthClientID := mustEnv("OAUTH_CLIENT_ID")
	gcsBucket := os.Getenv("GCS_BUCKET")

	// Validate Google ID tokens using Google's public JWKS (via briefcase-internal).
	tokenValidator := middleware.NewValidator(oauthClientID)

	// Initialize Firestore client.
	dbClient, err := db.NewClient(ctx, gcpProject)
	if err != nil {
		log.Fatalf("db.NewClient: %v", err)
	}
	defer dbClient.Close()

	// Initialize Cloud Storage client (optional; required for fetching large docs).
	var gcsClient *storage.GCSClient
	if gcsBucket != "" {
		gcsClient, err = storage.NewGCSClient(ctx, gcsBucket)
		if err != nil {
			log.Fatalf("storage.NewGCSClient: %v", err)
		}
	} else {
		log.Println("GCS_BUCKET not set — large doc downloads will fail")
	}

	svc := &routes.Services{
		DB:  dbClient,
		GCS: gcsClient,
	}

	mux := http.NewServeMux()
	routes.Register(mux, tokenValidator, svc)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           middleware.CORS(mux),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		log.Printf("briefcase-api listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return v
}
