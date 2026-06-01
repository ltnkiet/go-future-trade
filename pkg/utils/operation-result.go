package utils

import (
	"go-future-trade/pkg/shared"
	"net/http"
)

func OkResult(data any) shared.OperationResult {
	return shared.OperationResult{
		Success: true,
		Data: data,
		HttpCode: http.StatusOK,
	}
}

func ConflictResult(message, code string) shared.OperationResult {
	return shared.OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusConflict,
	}
}

func NotFoundResult(message, code string) shared.OperationResult {
	return shared.OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusNotFound,
	}
}

func UnauthorizedResult(message, code string) shared.OperationResult {
	return shared.OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusUnauthorized,
	}
}

func UnprocessableEntityResult(message, code string) shared.OperationResult {
	return shared.OperationResult{
		Success: false,
		Message: message,
		Code: code,
		HttpCode: http.StatusUnprocessableEntity,
	}
}

func InternalServerResult(message, code string) shared.OperationResult {
	return shared.OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusInternalServerError,
	}
}