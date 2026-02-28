package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang-backend/config"

	"go.mongodb.org/mongo-driver/bson"
)

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

func (r *repository) Create(u User) error {

	col := config.DB.Collection("users")
	fmt.Printf("Inserting user: %+v\n", u)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := col.InsertOne(ctx, u)
	return err
}

func (r *repository) List() ([]User, error) {

	col := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := col.Find(ctx, map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *repository) FindByEmail(email string) (*User, error) {

	col := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var u *User
	err := col.FindOne(ctx, bson.M{"email": email}).Decode(&u)
	if err != nil {
		return nil, errors.New("user not found")
	}

	return u, nil
}
