package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func getInt(c *gin.Context, key string, def int) int {
	v := c.Query(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func getString(c *gin.Context, key string) string {
	return c.Query(key)
}
