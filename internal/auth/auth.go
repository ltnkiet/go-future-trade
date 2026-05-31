package auth

import (
	"context"
	"go-future-trade/internal/user"
	"go-future-trade/pkg/shared"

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
	found, err := a.userService.FindOne(&user.User{Email: body.Email})
	if err != nil {
		return shared.NotFoundResult("user not found", "USER_NOT_FOUND")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(found.Password), []byte(body.Password)); err != nil {
		return shared.UnauthorizedResult("incorrect password", "INCORRECT_PASSWORD")
	}

	return shared.OkResult(found)
}
