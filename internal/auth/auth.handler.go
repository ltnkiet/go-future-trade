package auth

import (
	"go-future-trade/internal/user"
	"go-future-trade/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *AuthService
	userService *user.UserService
}

func NewAuthHandler(authService *AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: authService.userService,
	}
}

func (h *AuthHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.POST("/login", h.login)
	r.POST("/register", h.register)
}

func (h *AuthHandler) login(c *gin.Context) {
	var body LoginBody
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.Respond(c, utils.UnprocessableEntityResult(err.Error(), "INVALID_BODY"))
		return
	}
	
	utils.Respond(c, h.authService.Login(c.Request.Context(), body))
}

type RegisterBody struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *AuthHandler) register(c *gin.Context) {
	var body RegisterBody
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.Respond(c, utils.UnprocessableEntityResult(err.Error(), "INVALID_BODY"))
		return
	}

	utils.Respond(c, h.authService.Register(c.Request.Context(), body))
}
