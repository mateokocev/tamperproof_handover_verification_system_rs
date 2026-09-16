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

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/api"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/config"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/outbox"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/registry"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/shipment"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/migrations"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/bus"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

const (
	serviceName = "oms"
	schemaName  = "oms"
)

func main() {

	cfg := config.Load()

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

	domain := event.NewDomain(cfg.DomainName, cfg.DomainVersion, cfg.ChainID, cfg.AuditContract)
	repo := shipment.NewRepository(db, domain)
	parties := registry.NewClient(cfg.RegistryURL)
	router := api.New(repo, parties, cfg.DemoMode)

	eventBus, err := bus.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("%s: connect bus: %v", serviceName, err)
	}
	defer eventBus.Close()

	if err := eventBus.EnsureStream(context.Background()); err != nil {
		log.Fatalf("%s: ensure stream: %v", serviceName, err)
	}

	relayCtx, stopRelay := context.WithCancel(context.Background())
	go outbox.NewRelay(db, eventBus, time.Second).Run(relayCtx)
	log.Printf("%s outbox relay started", serviceName)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: router}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("%s: listen: %v", serviceName, err)
		}
	}()
	log.Printf("%s listening on :%s", serviceName, cfg.Port)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	stopRelay()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("%s: shutdown: %v", serviceName, err)
	}
	log.Printf("%s stopped", serviceName)
}
