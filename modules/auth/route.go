package auth

import (
	"golang-backend/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	controller := AuthController()
	r.POST("/login", controller.Login)

	// Protected routes with JWT middleware
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", controller.GetProfile)
	}
}
