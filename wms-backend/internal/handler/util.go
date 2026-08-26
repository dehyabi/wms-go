package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/middleware"
)

func respondErr(c *gin.Context, err error) {
	if e, ok := apperr.As(err); ok {
		c.AbortWithStatusJSON(e.Status, gin.H{
			"code":       e.Code,
			"message":    e.Message,
			"detail":     e.Detail,
			"request_id": c.GetString(middleware.RequestIDKey),
		})
		return
	}
	c.AbortWithStatusJSON(apperr.ErrInternal.Status, gin.H{
		"code":       apperr.ErrInternal.Code,
		"message":    apperr.ErrInternal.Message,
		"request_id": c.GetString(middleware.RequestIDKey),
	})
}

func nowUnix() int64 { return time.Now().Unix() }
