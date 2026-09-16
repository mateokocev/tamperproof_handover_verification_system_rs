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

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/internal/api"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/internal/config"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/internal/oms"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/internal/order"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/migrations"
)

const (
	serviceName = "webshop"
	schemaName  = "webshop"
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

	repo := order.NewRepository(db)
	omsClient := oms.NewClient(cfg.OMSURL)
	router := api.New(repo, omsClient)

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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("%s: shutdown: %v", serviceName, err)
	}
	log.Printf("%s stopped", serviceName)
}
