package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/middleware"
	"github.com/wms/wms-backend/internal/service"
)

type InventoryHandler struct {
	svc *service.InventoryService
	log zerolog.Logger
}

func NewInventoryHandler(svc *service.InventoryService, log zerolog.Logger) *InventoryHandler {
	return &InventoryHandler{svc: svc, log: log}
}

func (h *InventoryHandler) List(c *gin.Context) {
	page := getInt(c, "page", 1)
	pageSize := getInt(c, "page_size", 50)

	var productID, locationID *uuid.UUID
	if v := c.Query("product_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			respondErr(c, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Invalid product_id"))
			return
		}
		productID = &id
	}
	if v := c.Query("location_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			respondErr(c, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Invalid location_id"))
			return
		}
		locationID = &id
	}

	rows, total, err := h.svc.List(c.Request.Context(), productID, locationID, page, pageSize)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     rows,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

func (h *InventoryHandler) Summary(c *gin.Context) {
	s, err := h.svc.Summary(c.Request.Context())
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *InventoryHandler) Adjust(c *gin.Context) {
	var in service.AdjustmentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondErr(c, apperr.Wrap(apperr.ErrValidation.Status, "VALIDATION", err.Error(), err))
		return
	}
	uid, err := uuid.Parse(c.GetString(middleware.UserIDKey))
	if err != nil {
		respondErr(c, apperr.New(401, "UNAUTHORIZED", "Invalid user"))
		return
	}
	if err := h.svc.Adjust(c.Request.Context(), in, uid); err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *InventoryHandler) Transfer(c *gin.Context) {
	var in service.TransferInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondErr(c, apperr.Wrap(apperr.ErrValidation.Status, "VALIDATION", err.Error(), err))
		return
	}
	uid, err := uuid.Parse(c.GetString(middleware.UserIDKey))
	if err != nil {
		respondErr(c, apperr.New(401, "UNAUTHORIZED", "Invalid user"))
		return
	}
	if err := h.svc.Transfer(c.Request.Context(), in, uid); err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *InventoryHandler) Movements(c *gin.Context) {
	page := getInt(c, "page", 1)
	pageSize := getInt(c, "page_size", 50)
	var productID *uuid.UUID
	if v := c.Query("product_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			respondErr(c, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Invalid product_id"))
			return
		}
		productID = &id
	}
	rows, total, err := h.svc.Movements(c.Request.Context(), productID, page, pageSize)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items":     rows,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
