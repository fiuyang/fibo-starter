package auth

import (
	"fibo/internal/repository"
	"github.com/google/uuid"
	"time"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email" example:"exo@local.host"`
	Password string `json:"password" validate:"required" example:"password"`
}

type LoginResponse struct {
	ExpiredAt    time.Time       `json:"expired_at"`
	Token        string          `json:"token"`
	RefreshToken string          `json:"refresh_token"`
	Profile      ProfileResponse `json:"profile"`
}

type RegisterRequest struct {
	Username string              `json:"username" validate:"required,min=3,max=32" example:"exo"`
	Email    string              `json:"email" validate:"required,email" example:"exo@local.host"`
	Password string              `json:"password" validate:"required,min=8,max=32" example:"password"`
	Role     repository.UserRole `json:"role" validate:"required,oneof=admin manager cashier" example:"admin"`
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required,min=8,max=32" example:"password"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=32" example:"password"`
}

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
