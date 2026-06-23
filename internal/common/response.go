package common

import (
	"fibo/internal/common/pagination"
	"github.com/gofiber/fiber/v3"
)

type ResponseSuccess struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message,omitempty"`
	Data    any                    `json:"data,omitempty"`
	Paging  *pagination.Pagination `json:"paging,omitempty"`
}

type ResponseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Error   any    `json:"error,omitempty"`
}

type ResponseValidate struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Errors  any    `json:"errors,omitempty"`
}

type FieldError struct {
	Field     string `json:"field" example:"email"`
	Message   string `json:"message" example:"email must be a valid email address"`
	Condition string `json:"condition" example:"email"`
}

func Response(c fiber.Ctx, code int, message string, data any, paging *pagination.Pagination) error {
	return c.Status(code).JSON(ResponseSuccess{
		Code:    code,
		Message: message,
		Data:    data,
		Paging:  paging,
	})
}

// =============================================
// Json Mapping Notation Swagger
// =============================================

// --- SUCCESS RESPONSES ---

// JsonSuccess represents a success response with data
// @Description Success response with data
type JsonSuccess struct {
	Code    int         `json:"code"    example:"200"`
	Message string      `json:"message" example:"success"`
	Data    interface{} `json:"data"`
}

// JsonPaging represents a success response with pagination
// @Description Success response with pagination
type JsonPaging struct {
	Code    int                   `json:"code"    example:"200"`
	Message string                `json:"message" example:"success"`
	Data    interface{}           `json:"data"`
	Paging  pagination.Pagination `json:"paging"`
}

// --- ERROR RESPONSES ---

// JsonValidation represents a validation error response
// @Description Validation failed response
type JsonValidation struct {
	Code    int          `json:"code"    example:"400"`
	Message string       `json:"message" example:"Validation Failed"`
	Errors  []FieldError `json:"errors"`
}

// JsonBadRequest represents a bad request error response
// @Description Bad request response
type JsonBadRequest struct {
	Code    int    `json:"code"    example:"400"`
	Message string `json:"message" example:"Bad Request"`
	Error   string `json:"error"   example:"Invalid user ID format"`
}

// JsonUnauthorized represents an unauthorized error response
// @Description Unauthorized response
type JsonUnauthorized struct {
	Code    int    `json:"code"    example:"401"`
	Message string `json:"message" example:"Unauthorized"`
	Error   string `json:"error"   example:"missing or invalid token"`
}

// JsonForbidden represents a forbidden error response
// @Description Forbidden response
type JsonForbidden struct {
	Code    int    `json:"code"    example:"403"`
	Message string `json:"message" example:"Forbidden"`
	Error   string `json:"error"   example:"You are not authorized to change user roles"`
}

// JsonNotFound represents a not found error response
// @Description Not found response
type JsonNotFound struct {
	Code    int    `json:"code"    example:"404"`
	Message string `json:"message" example:"Not Found"`
	Error   string `json:"error"   example:"user not found"`
}

// JsonConflict represents a conflict error response
// @Description Conflict response
type JsonConflict struct {
	Code    int    `json:"code"    example:"409"`
	Message string `json:"message" example:"Conflict"`
	Error   string `json:"error"   example:"email already exists"`
}

// JsonInternalServer represents an internal server error response
// @Description Internal server error response
type JsonInternalServer struct {
	Code    int    `json:"code"    example:"500"`
	Message string `json:"message" example:"Internal Server Error"`
	Error   string `json:"error"   example:"something went wrong"`
}
