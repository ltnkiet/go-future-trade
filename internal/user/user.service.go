package user

import (
	"go-future-trade/pkg/services"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string
	Email    string
	Password string
}

type UserService struct {
	*services.Repository[User]
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		Repository: services.NewRepository[User](db),
	}
}


