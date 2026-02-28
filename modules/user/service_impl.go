package user

import (
	"errors"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"golang-backend/pkg/utils"
)

type service struct {
	repo Repository
}

func NewService() Service {
	repo := NewRepository()
	return &service{repo}
}

func (s *service) Create(
	req CreateUserRequest,
) (UserResponse, error) {

	// Check if email already exists
	_, err := s.repo.FindByEmail(req.Email)
	if err == nil {
		// Email exists
		return UserResponse{}, errors.New(utils.EmailAlreadyExists)
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return UserResponse{}, err
	}

	user := User{
		ID:       primitive.NewObjectID(),
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
	}

	err = s.repo.Create(user)
	if err != nil {
		return UserResponse{}, err
	}

	return UserResponse{
		ID:    user.ID.Hex(),
		Name:  user.Name,
		Email: user.Email,
	}, nil
}

func (s *service) List() ([]UserResponse, error) {

	users, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	var responses []UserResponse
	for _, user := range users {
		responses = append(responses, UserResponse{
			ID:    user.ID.Hex(),
			Name:  user.Name,
			Email: user.Email,
		})
	}

	return responses, nil
}
