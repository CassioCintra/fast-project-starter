package handler

import (
	"net/http"

	"github.com/example/app/pkg/response"
	"github.com/gin-gonic/gin"
)

func RegisterHealthRoutes(rg *gin.RouterGroup) {
	rg.GET("/ping", ping)
}

func ping(c *gin.Context) {
	c.JSON(http.StatusOK, response.OK("pong"))
}
