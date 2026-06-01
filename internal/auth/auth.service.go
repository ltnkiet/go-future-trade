package auth

import (
	"context"
	"go-future-trade/internal/models"
	"go-future-trade/internal/user"
	"go-future-trade/pkg/shared"
	"go-future-trade/pkg/utils"

	"golang.org/x/crypto/bcrypt"
)

type LoginBody struct {
	Email    string
	Password string
}

type AuthService struct {
	userService *user.UserService
}

func NewAuthService(userService *user.UserService) *AuthService {
	return &AuthService{userService: userService}
}

func (a *AuthService) Login(ctx context.Context, body LoginBody) shared.OperationResult {
	found, err := a.userService.FindOne(&models.User{Email: body.Email})
	if err != nil {
		return utils.NotFoundResult("user not found", "USER_NOT_FOUND")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(found.Password), []byte(body.Password)); err != nil {
		return utils.UnauthorizedResult("incorrect password", "INCORRECT_PASSWORD")
	}

	return utils.OkResult(found)
}

func (a *AuthService) Register(ctx context.Context, body RegisterBody) shared.OperationResult {
	if _, err := a.userService.FindOne(&models.User{Email: body.Email}); err == nil {
		return utils.ConflictResult("email already in use", "EMAIL_TAKEN")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return utils.InternalServerResult("failed to hash password", "HASH_ERROR")
	}

	user := &models.User{Name: body.Name, Email: body.Email, Password: string(hashed)}
	if err := a.userService.Create(user); err != nil {
		return utils.InternalServerResult(err.Error(), "CREATE_ERROR")
	}

	user.Password = ""
	return utils.OkResult(user)

}