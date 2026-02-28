package auth

import "golang-backend/modules/user"

type Repository interface {
	FindByEmail(email string) (*user.User, error)
}
