package user

type Service interface {
	Create(CreateUserRequest) (UserResponse, error)
	List() ([]UserResponse, error)
}
