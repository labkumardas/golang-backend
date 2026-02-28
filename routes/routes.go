package routes

import (
	"golang-backend/modules/auth"
	"golang-backend/modules/user"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {

	api := r.Group("/api")

	user.RegisterRoutes(api)
	auth.RegisterRoutes(api)
}
