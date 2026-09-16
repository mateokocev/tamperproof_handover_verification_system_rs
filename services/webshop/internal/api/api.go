package api

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/internal/oms"
	"github.com/mateokocev/tamperproof_handover_verification_system_rs/services/webshop/internal/order"
)

func New(repo *order.Repository, omsClient *oms.Client) *gin.Engine {

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "webshop"})
	})

	r.POST("/materials", func(c *gin.Context) {
		var m order.Material
		if err := c.ShouldBindJSON(&m); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if m.Code == "" || m.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "code and name are required"})
			return
		}
		created, err := repo.CreateMaterial(c.Request.Context(), m)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create material"})
			return
		}
		c.JSON(http.StatusCreated, created)
	})

	r.GET("/materials", func(c *gin.Context) {
		materials, err := repo.ListMaterials(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list materials"})
			return
		}
		c.JSON(http.StatusOK, materials)
	})

	r.POST("/orders", func(c *gin.Context) {
		var o order.Order
		if err := c.ShouldBindJSON(&o); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := o.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := o.VerifySignature(); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		ship, err := omsClient.CreateShipment(c.Request.Context(), oms.ShipmentRequest{
			OrderRef:         o.OrderRef,
			OrdererPartyID:   o.OrdererPartyID,
			ProviderPartyID:  o.ProviderPartyID,
			CurrentCustodian: o.ProviderAddress,
		})
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "could not create shipment in OMS: " + err.Error()})
			return
		}

		created, err := repo.CreateOrder(c.Request.Context(), o)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not store order"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"order": created, "shipment": ship})
	})

	r.GET("/orders", func(c *gin.Context) {
		orders, err := repo.ListOrders(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list orders"})
			return
		}
		c.JSON(http.StatusOK, orders)
	})

	return r
}
