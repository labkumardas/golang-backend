package auth

import (
	"errors"

	"golang-backend/pkg/utils"
)

var (
	ErrInvalidCredentials = errors.New(utils.InvalidEmailOrPassword)
)
