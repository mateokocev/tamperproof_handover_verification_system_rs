package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/notification/internal/api"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/notification/internal/config"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/notification/internal/notify"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/notification/migrations"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/bus"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

const (
	serviceName = "notification"
	schemaName  = "notify"
	durableName = "notification"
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

	repo := notify.NewRepository(db)

	eventBus, err := bus.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("%s: connect bus: %v", serviceName, err)
	}
	defer eventBus.Close()

	if err := eventBus.EnsureStream(context.Background()); err != nil {
		log.Fatalf("%s: ensure stream: %v", serviceName, err)
	}

	stop, err := eventBus.Consume(context.Background(), durableName, func(data []byte) error {
		var env event.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			log.Printf("%s: drop malformed envelope: %v", serviceName, err)
			return nil
		}

		addresses := []string{}
		if env.ToAddress != "" {
			addresses = append(addresses, env.ToAddress)
		}
		if env.FromAddress != "" {
			addresses = append(addresses, env.FromAddress)
		}

		n, err := repo.NotifyForEvent(context.Background(), env.EventID, addresses)
		if err != nil {
			log.Printf("%s: notify event %s: %v", serviceName, env.EventID, err)
			return err
		}
		log.Printf("%s: event seq=%d (%s) -> %d notification(s)", serviceName, env.SequenceNo, env.Status, n)
		return nil
	})
	if err != nil {
		log.Fatalf("%s: consume: %v", serviceName, err)
	}
	defer stop()
	log.Printf("%s consuming subject %q", serviceName, bus.Subject)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: api.New(repo)}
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
