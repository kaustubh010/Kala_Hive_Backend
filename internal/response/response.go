package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message,omitempty"`
	Data    any             `json:"data,omitempty"`
	Error   *ErrorResponse  `json:"error,omitempty"`
	Meta    any             `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields,omitempty"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

type AppError struct {
	Status    int
	Code      string
	Message   string
	Fields    map[string]string
	Traceback string
}

func (e AppError) Error() string {
	return e.Message
}

func BadRequest(message string) AppError {
	return AppError{
		Status:  http.StatusBadRequest,
		Code:    "bad_request",
		Message: message,
	}
}

func Unauthorized(message string) AppError {
	return AppError{
		Status:  http.StatusUnauthorized,
		Code:    "unauthorized",
		Message: message,
	}
}

func Forbidden(message string) AppError {
	return AppError{
		Status:  http.StatusForbidden,
		Code:    "forbidden",
		Message: message,
	}
}

func NotFound(message string) AppError {
	return AppError{
		Status:  http.StatusNotFound,
		Code:    "not_found",
		Message: message,
	}
}

func Conflict(message string) AppError {
	return AppError{
		Status:  http.StatusConflict,
		Code:    "conflict",
		Message: message,
	}
}

func TooManyRequests(message string) AppError {
	return AppError{
		Status:  http.StatusTooManyRequests,
		Code:    "too_many_requests",
		Message: message,
	}
}

func JSON(c *gin.Context, status int, message string, data any) {
	c.JSON(status, Envelope{
		Success: status < 400,
		Message: message,
		Data:    data,
	})
}

func Paginated(
	c *gin.Context,
	status int,
	message string,
	data any,
	meta PaginationMeta,
) {
	c.JSON(status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func JSONMeta(
	c *gin.Context,
	status int,
	message string,
	data any,
	meta any,
) {
	c.JSON(status, Envelope{
		Success: status < 400,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func Error(c *gin.Context, err error) {
	var appErr AppError

	if err == nil || !errors.As(err, &appErr) {
		appErr = AppError{
			Status:  http.StatusInternalServerError,
			Code:    "internal_error",
			Message: "internal server error",
		}
	}

	c.JSON(appErr.Status, Envelope{
		Success: false,
		Message: appErr.Message,
		Error: &ErrorResponse{
			Code:   appErr.Code,
			Fields: appErr.Fields,
		},
	})
}