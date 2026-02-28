package user

import (
	"net/http"
	"strings"

	"golang-backend/pkg/response"
	"golang-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service Service
}

func NewController() *Controller {
	service := NewService()
	return &Controller{service}
}

func (c *Controller) Create(ctx *gin.Context) {

	var req CreateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, response.Error(http.StatusBadRequest, err.Error()))
		return
	}

	res, err := c.service.Create(req)
	if err != nil {
		// Check if it's an email already exists error
		if strings.Contains(err.Error(), utils.EmailAlreadyExists) {
			ctx.JSON(http.StatusBadRequest, response.Error(http.StatusBadRequest, err.Error()))
			return
		}
		ctx.JSON(http.StatusInternalServerError, response.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, response.Success(http.StatusCreated, utils.UserCreatedSuccess, res))
}

func (c *Controller) List(ctx *gin.Context) {

	res, err := c.service.List()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, response.Error(http.StatusInternalServerError, err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, response.Success(http.StatusOK, utils.UsersRetrievedSuccess, res))
}
