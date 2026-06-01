package user

import (
	"go-future-trade/internal/models"
	"go-future-trade/pkg/services"

	"gorm.io/gorm"
)


type UserService struct {
	*services.Repository[models.User]
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		Repository: services.NewRepository[models.User](db),
	}
}


