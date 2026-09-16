package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/registry/internal/party"
)

type PartyHandler struct {
	repo *party.Repository
}

func NewPartyHandler(repo *party.Repository) *PartyHandler {

	return &PartyHandler{repo: repo}
}

func (h *PartyHandler) Create(c *gin.Context) {

	var p party.Party
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := p.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.repo.Create(c.Request.Context(), p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create party"})
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *PartyHandler) List(c *gin.Context) {

	parties, err := h.repo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list parties"})
		return
	}

	c.JSON(http.StatusOK, parties)
}

func (h *PartyHandler) GetByAddress(c *gin.Context) {

	address := c.Param("address")

	p, err := h.repo.GetByAddress(c.Request.Context(), address)
	if errors.Is(err, party.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "party not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get party"})
		return
	}

	c.JSON(http.StatusOK, p)
}

func (h *PartyHandler) UpdateStatus(c *gin.Context) {

	address := c.Param("address")

	var req struct {
		Status party.Status `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !req.Status.Valid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	updated, err := h.repo.UpdateStatus(c.Request.Context(), address, req.Status)
	if errors.Is(err, party.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "party not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update party"})
		return
	}

	c.JSON(http.StatusOK, updated)
}
