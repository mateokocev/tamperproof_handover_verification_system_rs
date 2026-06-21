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

	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/migrations"
)

const (
	serviceName = "audit-chain-writer"
	schemaName  = "audit"
)

func main() {
	port := env("PORT", "8080")
	dsn := env("DATABASE_URL", "postgres://dev:dev@localhost:5432/handover?sslmode=disable")

	if err := migrations.Run(dsn, schemaName); err != nil {
		log.Fatalf("%s: migrations: %v", serviceName, err)
	}

	router := gin.Default()
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": serviceName})
	})

	srv := &http.Server{Addr: ":" + port, Handler: router}
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("%s: listen: %v", serviceName, err)
		}
	}()
	log.Printf("%s listening on :%s", serviceName, port)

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

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
