package auth

import (
	"net/http"

	"golang-backend/pkg/response"
	"golang-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service Service
}

func AuthController() *Controller {
	service := AuthService()
	return &Controller{service}
}

func (c *Controller) Login(ctx *gin.Context) {
	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(http.StatusBadRequest, err.Error()))
		return
	}

	res, err := c.service.Login(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(http.StatusOK, utils.LoginSuccess, res))
}

func (c *Controller) GetProfile(ctx *gin.Context) {
	userID := ctx.GetString("userID")
	email := ctx.GetString("email")

	profileData := map[string]interface{}{
		"userID": userID,
		"email":  email,
	}

	ctx.JSON(http.StatusOK, response.Success(http.StatusOK, "Profile retrieved", profileData))
}
