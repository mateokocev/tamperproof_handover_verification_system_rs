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

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/audit"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/chain"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/config"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/oms"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/internal/verify"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/audit-chain-writer/migrations"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/bus"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/shared/event"
)

const (
	serviceName = "audit-chain-writer"
	schemaName  = "audit"
	durableName = "audit-chain-writer"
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

	repo := audit.NewRepository(db)

	chainClient, err := chain.NewClient(cfg.EthRPCURL, cfg.AuditLogAddress, cfg.ChainKey, cfg.ChainID)
	if err != nil {
		log.Fatalf("%s: connect chain: %v", serviceName, err)
	}
	defer chainClient.Close()
	log.Printf("%s anchoring to AuditLog %s on %s", serviceName, cfg.AuditLogAddress, cfg.EthRPCURL)

	domain := event.NewDomain(cfg.DomainName, cfg.DomainVersion, cfg.ChainID, cfg.EIP712Contract)
	verifier := verify.NewVerifier(oms.NewClient(cfg.OMSURL), chainClient, domain)

	eventBus, err := bus.Connect(cfg.NATSURL)
	if err != nil {
		log.Fatalf("%s: connect bus: %v", serviceName, err)
	}
	defer eventBus.Close()

	if err := eventBus.EnsureStream(context.Background()); err != nil {
		log.Fatalf("%s: ensure stream: %v", serviceName, err)
	}

	stop, err := eventBus.Consume(context.Background(), durableName, func(data []byte) error {
		ctx := context.Background()

		var env event.Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			log.Printf("%s: drop malformed envelope: %v", serviceName, err)
			return nil
		}

		status, err := repo.Ensure(ctx, env)
		if err != nil {
			log.Printf("%s: ensure %s: %v", serviceName, env.EventHash, err)
			return err
		}
		if status == "CONFIRMED" {
			return nil
		}

		txHash, block, already, err := chainClient.AnchorHex(ctx, env.EventHash, env.ToAddress)
		if err != nil {
			log.Printf("%s: anchor %s: %v", serviceName, env.EventHash, err)
			_ = repo.MarkFailed(ctx, env.EventHash, err.Error())
			return err
		}

		if err := repo.MarkConfirmed(ctx, env.EventHash, txHash, block); err != nil {
			log.Printf("%s: mark confirmed %s: %v", serviceName, env.EventHash, err)
			return err
		}

		if already {
			log.Printf("%s: %s already on-chain at block %d", serviceName, env.EventHash, block)
		} else {
			log.Printf("%s: anchored %s → tx %s block %d", serviceName, env.EventHash, txHash, block)
		}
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
	router.GET("/verify/shipments/:id", func(c *gin.Context) {
		verdicts, err := verifier.VerifyShipment(c.Request.Context(), c.Param("id"))
		if errors.Is(err, oms.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "shipment not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, verdicts)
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
