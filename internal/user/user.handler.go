package user

import (
	"go-future-trade/pkg/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *UserService
}

func NewUserHandler(userService *UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) RegisterRoutes(r *gin.RouterGroup) {
	r.GET("/:id", h.findByID)
}

func (h *UserHandler) findByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.Respond(c, utils.UnprocessableEntityResult("invalid id", "INVALID_ID"))
		return
	}

	user, err := h.userService.FindByID(id)
	if err != nil {
		utils.Respond(c, utils.NotFoundResult("user not found", "USER_NOT_FOUND"))
		return
	}

	user.Password = ""
	utils.Respond(c, utils.OkResult(user))
}
