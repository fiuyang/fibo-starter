package user

import (
	"fibo/internal/common/pagination"
	"fibo/internal/repository"
	"time"

	"github.com/google/uuid"
)

type ProfileResponse struct {
	ID        uuid.UUID           `json:"id"         example:"019eeed1-25d5-75ef-957f-b65ac2084658"`
	Username  string              `json:"username"   example:"admin"`
	Email     string              `json:"email"      example:"admin@example.com"`
	CreatedAt time.Time           `json:"created_at" example:"2026-06-22T17:12:24.663125+07:00"`
	UpdatedAt time.Time           `json:"updated_at" example:"2026-06-22T17:12:24.663125+07:00"`
	DeletedAt *time.Time          `json:"deleted_at,omitempty"`
	Avatar    *string             `json:"avatar" swaggertype:"string" extensions:"x-nullable=true"`
	Role      repository.UserRole `json:"role"       example:"admin"`
	IsActive  bool                `json:"is_active"  example:"true"`
}

type UsersRequest struct {
	pagination.PaginationRequest
	Role   *repository.UserRole `form:"role"   json:"role,omitempty"`
	Status *string              `form:"status" json:"status"          validate:"omitempty,oneof=active deleted all"`
}

type UsersResponse struct {
	Users      []ProfileResponse     `json:"users"`
	Pagination pagination.Pagination `json:"pagination"`
}

type CreateUserRequest struct {
	Username string              `json:"username"  validate:"required,min=3,max=50"           example:"admin"`
	Email    string              `json:"email"     validate:"required,email,max=100"          example:"admin@example.com"`
	Password string              `json:"password"  validate:"required,min=6,max=100"          example:"password"`
	Role     repository.UserRole `json:"role"      validate:"required,oneof=admin manager cashier" example:"admin"`
	IsActive *bool               `json:"is_active,omitempty"                                  swaggertype:"boolean" example:"true"`
}

type UpdateUserRequest struct {
	Username *string              `json:"username,omitempty" validate:"omitempty,min=3,max=50"              example:"admin"`
	Email    *string              `json:"email,omitempty"    validate:"omitempty,email,max=100"             example:"admin@example.com"`
	Role     *repository.UserRole `json:"role,omitempty"     validate:"omitempty,oneof=admin manager cashier" example:"admin"`
	IsActive *bool                `json:"is_active,omitempty"                                               swaggertype:"boolean" example:"true"`
}
