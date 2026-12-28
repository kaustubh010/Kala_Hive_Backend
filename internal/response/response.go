package response

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Envelope struct {
	Success bool           `json:"success"`
	Message string         `json:"message,omitempty"`
	Data    any            `json:"data,omitempty"`
	Error   *ErrorResponse `json:"error,omitempty"`
	Meta    any            `json:"meta,omitempty"`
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

func PayloadTooLarge(message string) AppError {
	return AppError{
		Status:  http.StatusRequestEntityTooLarge,
		Code:    "payload_too_large",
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

func InternalError(message string) AppError {
	return AppError{
		Status:  http.StatusInternalServerError,
		Code:    "internal_error",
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

func translateDBError(err error) (AppError, bool) {
	if errors.Is(err, pgx.ErrNoRows) {
		return NotFound("requested resource not found"), true
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return AppError{}, false
	}

	switch pgErr.Code {
	case "23505": // unique_violation
		if pgErr.Detail != "" {
			return Conflict(fmt.Sprintf("duplicate value: %s", pgErr.Detail)), true
		}
		if pgErr.ConstraintName != "" {
			return Conflict(fmt.Sprintf("duplicate value violates unique constraint '%s'", pgErr.ConstraintName)), true
		}
		return Conflict(pgErr.Message), true

	case "23503": // foreign_key_violation
		if pgErr.Detail != "" {
			return BadRequest(fmt.Sprintf("invalid reference: %s", pgErr.Detail)), true
		}
		if pgErr.ConstraintName != "" {
			return BadRequest(fmt.Sprintf("invalid reference violates foreign key constraint '%s'", pgErr.ConstraintName)), true
		}
		return BadRequest(pgErr.Message), true

	case "23502": // not_null_violation
		if pgErr.ColumnName != "" {
			return BadRequest(fmt.Sprintf("missing required field '%s'", pgErr.ColumnName)), true
		}
		return BadRequest(pgErr.Message), true

	case "23514": // check_violation
		if pgErr.ConstraintName != "" {
			return BadRequest(fmt.Sprintf("value violates constraint '%s'", pgErr.ConstraintName)), true
		}
		return BadRequest(pgErr.Message), true

	case "22P02": // invalid_text_representation (e.g. bad UUID, integer)
		return BadRequest(fmt.Sprintf("invalid input format: %s", pgErr.Message)), true

	case "22001": // string_data_right_truncation
		return BadRequest(fmt.Sprintf("input value is too long: %s", pgErr.Message)), true

	default:
		return InternalError(fmt.Sprintf("database error (%s): %s", pgErr.Code, pgErr.Message)), true
	}
}

func Error(c *gin.Context, err error) {
	var appErr AppError

	switch {
	case err == nil:
		appErr = InternalError("unknown error occurred")
	case errors.As(err, &appErr):
		// Already a structured AppError.
	default:
		if dbErr, ok := translateDBError(err); ok {
			appErr = dbErr
		} else {
			appErr = InternalError(err.Error())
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
