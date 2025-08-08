package api

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func RegisterEndpoints(router *gin.Engine) {
	WebDAVHandler(router)

	router.GET("/", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{"status": "success", "message": "Welcome"})
	})
}
