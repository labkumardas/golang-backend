package user

type Repository interface {
	Create(User) error
	List() ([]User, error)
	FindByEmail(email string) (*User, error)
}
