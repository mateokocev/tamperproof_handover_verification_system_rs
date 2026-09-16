package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/registry"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/shipment"
)

func New(repo *shipment.Repository, parties *registry.Client, demoMode bool) *gin.Engine {

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "oms"})
	})

	h := NewShipmentHandler(repo, parties)
	r.POST("/shipments", h.Create)
	r.GET("/shipments", h.List)
	r.GET("/shipments/:id", h.Get)
	r.POST("/shipments/:id/events", h.AppendEvent)
	r.GET("/shipments/:id/events", h.ListEvents)

	if demoMode {
		d := NewDemoHandler(repo)
		r.PUT("/demo/shipments/:id/events/:seq/payload", d.ReplacePayload)
	}

	return r
}
