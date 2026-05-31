package shared

import "net/http"

type OperationResult struct {
	Success  bool
	Data     any
	Message  string
	Code     string
	HttpCode int
}

func OkResult(data any) OperationResult {
	return OperationResult{
		Success:  true,
		Data:     data,
		HttpCode: http.StatusOK,
	}
}

func ConflictResult(message, code string) OperationResult {
	return OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusConflict,
	}
}

func NotFoundResult(message, code string) OperationResult {
	return OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusNotFound,
	}
}

func UnauthorizedResult(message, code string) OperationResult {
	return OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusUnauthorized,
	}
}

func InternalServerResult(message, code string) OperationResult {
	return OperationResult{
		Success:  false,
		Message:  message,
		Code:     code,
		HttpCode: http.StatusInternalServerError,
	}
}
