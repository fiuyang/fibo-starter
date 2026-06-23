package exception

import "net/http"

type AppError struct {
	Code    int
	Message string
	Errors  any
}

func (e *AppError) Error() string {
	return e.Message
}

func NewBadRequestError(errors interface{}) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: "Bad Request",
		Errors:  errors,
	}
}

func NewNotFoundError(errors interface{}) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: "Not Found",
		Errors:  errors,
	}
}

func NewUnauthorizedError(errors interface{}) *AppError {
	return &AppError{
		Code:    http.StatusUnauthorized,
		Message: "Unauthorized",
		Errors:  errors,
	}
}

func NewForbiddenError(errors interface{}) *AppError {
	return &AppError{
		Code:    http.StatusForbidden,
		Message: "Forbidden",
		Errors:  errors,
	}
}

func NewInternalServerError(errors interface{}) *AppError {
	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: "Internal Server Error",
		Errors:  errors,
	}
}

func NewConflictError(errors interface{}) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Message: "Conflict",
		Errors:  errors,
	}
}
