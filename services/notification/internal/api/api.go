package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/notification/internal/notify"
)

func New(repo *notify.Repository) *gin.Engine {

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "notification"})
	})

	r.POST("/recipients", func(c *gin.Context) {
		var rec notify.Recipient
		if err := c.ShouldBindJSON(&rec); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := rec.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		created, err := repo.CreateRecipient(c.Request.Context(), rec)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create recipient"})
			return
		}
		c.JSON(http.StatusCreated, created)
	})

	r.GET("/recipients", func(c *gin.Context) {
		recipients, err := repo.ListRecipients(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list recipients"})
			return
		}
		c.JSON(http.StatusOK, recipients)
	})

	r.GET("/notifications", func(c *gin.Context) {
		notifications, err := repo.ListNotifications(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list notifications"})
			return
		}
		c.JSON(http.StatusOK, notifications)
	})

	return r
}
