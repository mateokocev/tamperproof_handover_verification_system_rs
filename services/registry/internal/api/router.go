package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/registry/internal/party"
)

func New(repo *party.Repository) *gin.Engine {

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "registry"})
	})

	h := NewPartyHandler(repo)
	r.POST("/parties", h.Create)
	r.GET("/parties", h.List)
	r.GET("/parties/:address", h.GetByAddress)
	r.PATCH("/parties/:address/status", h.UpdateStatus)

	return r
}
