package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/courier/internal/board"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/courier/internal/config"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/bus"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

const serviceName = "courier"

func main() {

	cfg := config.Load()

	custody := board.New()

	eventBus, err := bus.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("%s: connect bus: %v", serviceName, err)
	}
	defer eventBus.Close()

	if err := eventBus.EnsureStream(context.Background()); err != nil {
		log.Fatalf("%s: ensure stream: %v", serviceName, err)
	}

	stop, err := eventBus.ConsumeAll(context.Background(), func(data []byte) error {
		var env event.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			log.Printf("%s: drop malformed envelope: %v", serviceName, err)
			return nil
		}
		custody.Apply(env)
		log.Printf("%s: shipment %s now held by %s (%s)", serviceName, env.ShipmentID, env.ToAddress, env.Status)
		return nil
	})
	if err != nil {
		log.Fatalf("%s: consume: %v", serviceName, err)
	}
	defer stop()
	log.Printf("%s consuming subject %q", serviceName, bus.Subject)

	router := gin.Default()
	router.Use(cors.Default())
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": serviceName})
	})
	router.GET("/custody", func(c *gin.Context) {
		c.JSON(http.StatusOK, custody.Snapshot())
	})
	router.GET("/custody/:address", func(c *gin.Context) {
		c.JSON(http.StatusOK, custody.Holding(c.Param("address")))
	})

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
