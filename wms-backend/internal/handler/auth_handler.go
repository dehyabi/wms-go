package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/middleware"
	"github.com/wms/wms-backend/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
	log zerolog.Logger
}

func NewAuthHandler(svc *service.AuthService, log zerolog.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, log: log}
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type refreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondErr(c, apperr.Wrap(apperr.ErrValidation.Status, "VALIDATION", err.Error(), err))
		return
	}
	res, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondErr(c, err)
		return
	}
	// Issue refresh token as httpOnly cookie for browser clients.
	secure := c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	c.SetCookie("wms_refresh", res.RefreshToken, int(res.RefreshExpiresAt.Unix()-nowUnix()), "/", "", secure, true)
	c.JSON(http.StatusOK, gin.H{
		"access_token":       res.AccessToken,
		"access_expires_at":  res.AccessExpiresAt,
		"refresh_expires_at": res.RefreshExpiresAt,
		"user":               res.User,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	// Accept refresh token from body OR cookie.
	var req refreshReq
	_ = c.ShouldBindJSON(&req)
	if req.RefreshToken == "" {
		req.RefreshToken = c.GetCookie("wms_refresh")
	}
	if req.RefreshToken == "" {
		respondErr(c, apperr.New(401, "INVALID_REFRESH", "Refresh token required"))
		return
	}
	res, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		respondErr(c, err)
		return
	}
	secure := c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
	c.SetCookie("wms_refresh", res.RefreshToken, int(res.RefreshExpiresAt.Unix()-nowUnix()), "/", "", secure, true)
	c.JSON(http.StatusOK, gin.H{
		"access_token":       res.AccessToken,
		"access_expires_at":  res.AccessExpiresAt,
		"refresh_expires_at": res.RefreshExpiresAt,
		"user":               res.User,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("wms_refresh", "", -1, "/", "", false, true)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	uidStr := c.GetString(middleware.UserIDKey)
	uid, err := uuid.Parse(uidStr)
	if err != nil {
		respondErr(c, errors.New("invalid user id in context"))
		return
	}
	user, err := h.svc.Me(c.Request.Context(), uid)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}
