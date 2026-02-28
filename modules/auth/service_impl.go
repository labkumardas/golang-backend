package auth

import (
	"golang-backend/pkg/auth"
	"golang-backend/pkg/utils"
)

type service struct {
	repo Repository
}

func AuthService() Service {
	repo := AuthRepository()
	return &service{repo}
}

func (s *service) Login(
	req LoginRequest,
) (LoginResponse, error) {

	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return LoginResponse{}, err
	}

	// Verify password
	if err := utils.VerifyPassword(user.Password, req.Password); err != nil {
		return LoginResponse{}, ErrInvalidCredentials
	}

	// Generate JWT token
	token, err := auth.GenerateToken(user.ID.Hex(), user.Email)
	if err != nil {
		return LoginResponse{}, err
	}

	return LoginResponse{
		ID:    user.ID.Hex(),
		Name:  user.Name,
		Email: user.Email,
		Token: token,
	}, nil
}
