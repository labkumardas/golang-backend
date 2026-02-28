package user

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.RouterGroup) {
	controller := NewController()
	r.POST("/users", controller.Create)
	r.GET("/users", controller.List)
}
