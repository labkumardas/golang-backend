package auth

import (
	"context"
	"errors"
	"time"

	"golang-backend/config"
	"golang-backend/modules/user"
	"golang-backend/pkg/utils"

	"go.mongodb.org/mongo-driver/bson"
)

type repository struct{}

func AuthRepository() Repository {
	return &repository{}
}

func (r *repository) FindByEmail(email string) (*user.User, error) {

	col := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u *user.User
	err := col.FindOne(ctx, bson.M{"email": email}).Decode(&u)
	if err != nil {
		return nil, errors.New(utils.UserNotFound)
	}

	return u, nil
}
