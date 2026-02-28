package auth

type Service interface {
	Login(LoginRequest) (LoginResponse, error)
}
