package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/shipment"
)

type replacePayloadRequest struct {
	Payload string `json:"payload"`
}

type DemoHandler struct {
	repo *shipment.Repository
}

func NewDemoHandler(repo *shipment.Repository) *DemoHandler {

	return &DemoHandler{repo: repo}
}

func (h *DemoHandler) ReplacePayload(c *gin.Context) {

	seq, err := strconv.Atoi(c.Param("seq"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "seq must be a number"})
		return
	}

	var req replacePayloadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !json.Valid([]byte(req.Payload)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload must be valid JSON"})
		return
	}

	previous, err := h.repo.ReplacePayload(c.Request.Context(), c.Param("id"), seq, req.Payload)
	if errors.Is(err, shipment.ErrEventNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "event not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not replace payload"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"previous_payload": previous})
}
