package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/registry"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/oms/internal/shipment"
)

var errPartyNotActive = errors.New("party is not active")

type ShipmentHandler struct {
	repo    *shipment.Repository
	parties *registry.Client
}

func NewShipmentHandler(repo *shipment.Repository, parties *registry.Client) *ShipmentHandler {

	return &ShipmentHandler{repo: repo, parties: parties}
}

func (h *ShipmentHandler) requireActive(ctx context.Context, address string) (registry.Party, error) {

	p, err := h.parties.GetByAddress(ctx, address)
	if err != nil {
		return registry.Party{}, err
	}
	if p.Status != "ACTIVE" {
		return registry.Party{}, fmt.Errorf("%w: %s is %s", errPartyNotActive, address, p.Status)
	}
	return p, nil
}

func writeAuthError(c *gin.Context, err error) {

	switch {
	case errors.Is(err, registry.ErrNotFound):
		c.JSON(http.StatusBadRequest, gin.H{"error": "signer is not a registered party"})
	case errors.Is(err, errPartyNotActive):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadGateway, gin.H{"error": "could not verify party with registry"})
	}
}

func (h *ShipmentHandler) Create(c *gin.Context) {

	var s shipment.Shipment
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := s.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.repo.CreateShipment(c.Request.Context(), s)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create shipment"})
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *ShipmentHandler) List(c *gin.Context) {

	shipments, err := h.repo.ListShipments(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list shipments"})
		return
	}

	c.JSON(http.StatusOK, shipments)
}

func (h *ShipmentHandler) Get(c *gin.Context) {

	id := c.Param("id")

	s, err := h.repo.GetShipment(c.Request.Context(), id)
	if errors.Is(err, shipment.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "shipment not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get shipment"})
		return
	}

	c.JSON(http.StatusOK, s)
}

func (h *ShipmentHandler) AppendEvent(c *gin.Context) {

	id := c.Param("id")

	var req shipment.AppendEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := c.Request.Context()
	receiver, err := h.requireActive(ctx, req.ToAddress)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	if role := req.Status.ReceiverRole(); role != "" && receiver.RoleDescriptor != role {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": fmt.Sprintf("%s must be received by a %s, not a %s", req.Status, role, receiver.RoleDescriptor),
		})
		return
	}
	if req.FromAddress != "" {
		if _, err := h.requireActive(ctx, req.FromAddress); err != nil {
			writeAuthError(c, err)
			return
		}
	}

	created, err := h.repo.AppendEvent(ctx, id, req)
	if errors.Is(err, shipment.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "shipment not found"})
		return
	}
	if errors.Is(err, shipment.ErrInvalidTransition) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, shipment.ErrChainConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if errors.Is(err, shipment.ErrSignature) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not append event"})
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (h *ShipmentHandler) ListEvents(c *gin.Context) {

	id := c.Param("id")

	events, err := h.repo.ListEvents(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list events"})
		return
	}

	c.JSON(http.StatusOK, events)
}
