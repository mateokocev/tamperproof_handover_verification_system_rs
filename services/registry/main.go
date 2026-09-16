package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/registry/internal/api"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/registry/internal/config"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/registry/internal/party"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/registry/migrations"
)

const (
	serviceName = "registry"
	schemaName  = "registry"
)

func main() {

	cfg := config.LoadConfig()

	if err := migrations.Run(cfg.DatabaseURL, schemaName); err != nil {
		log.Fatalf("%s: migrations: %v", serviceName, err)
	}

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("%s: open db: %v", serviceName, err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("%s: ping db: %v", serviceName, err)
	}

	repo := party.NewRepository(db)
	router := api.New(repo)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router}

	// goroutine : concurrency
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("%s: listen: %v", serviceName, err)
		}
	}()
	log.Printf("%s listening on :%s", serviceName, cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("%s: shutdown: %v", serviceName, err)
	}
	log.Printf("%s stopped", serviceName)
}
