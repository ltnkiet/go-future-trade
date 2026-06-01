package utils

import (
	"go-future-trade/pkg/shared"

	"github.com/gin-gonic/gin"
)

func Respond(c *gin.Context, result shared.OperationResult) {
	c.JSON(result.HttpCode, result)
}
