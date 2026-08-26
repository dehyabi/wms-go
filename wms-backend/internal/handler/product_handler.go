package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/service"
)

type ProductHandler struct {
	svc *service.ProductService
	log zerolog.Logger
}

func NewProductHandler(svc *service.ProductService, log zerolog.Logger) *ProductHandler {
	return &ProductHandler{svc: svc, log: log}
}

func (h *ProductHandler) List(c *gin.Context) {
	page := getInt(c, "page", 1)
	pageSize := getInt(c, "page_size", 20)
	search := getString(c, "q")
	res, err := h.svc.List(c.Request.Context(), search, page, pageSize)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var in service.ProductInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondErr(c, apperr.Wrap(apperr.ErrValidation.Status, "VALIDATION", err.Error(), err))
		return
	}
	p, err := h.svc.Create(c.Request.Context(), in)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *ProductHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondErr(c, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Invalid id"))
		return
	}
	p, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondErr(c, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Invalid id"))
		return
	}
	var in service.ProductInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondErr(c, apperr.Wrap(apperr.ErrValidation.Status, "VALIDATION", err.Error(), err))
		return
	}
	p, err := h.svc.Update(c.Request.Context(), id, in)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondErr(c, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Invalid id"))
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		respondErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
