package auth

import (
	"errors"
	"fibo/internal/common"
	"fibo/internal/config"
	"fibo/internal/exception"
	"fibo/internal/middleware"
	"fibo/pkg/logger"
	"fibo/pkg/utils"
	"fibo/pkg/validator"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"io"
	"mime/multipart"
	"time"
)

type IAuthHandler interface {
	UpdatePassword(c fiber.Ctx) error
	Login(c fiber.Ctx) error
	Logout(c fiber.Ctx) error

	Profile(c fiber.Ctx) error
	Register(c fiber.Ctx) error
	UpdateAvatar(c fiber.Ctx) error
	Refresh(c fiber.Ctx) error
}

type Handler struct {
	cfg       *config.AppConfig
	Service   IAuthService
	Log       logger.ILogger
	Validator validator.Validator
}

func NewAuthHandler(service IAuthService, log logger.ILogger, cfg *config.AppConfig) IAuthHandler {
	return &Handler{
		Service: service,
		Log:     log,
		cfg:     cfg,
	}
}

// UpdatePasswordHandler updates the password for the currently authenticated user.
// @Summary      Update password
// @Description  Update the password for the current user session (Roles: authenticated)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body UpdatePasswordRequest true "Password update details"
// @Success      200 {object} common.JsonSuccess{data=nil} "password updated successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin", "manager", "cashier"]
// @Router       /auth/me/password [put]
func (h *Handler) UpdatePassword(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	var userUUID uuid.UUID
	userVal := c.Locals("user_id")
	if userVal == nil {
		h.Log.Errorf("[UpdatePasswordHandler] Failed to get userID from context")
		return exception.NewBadRequestError("No user ID in context")
	}
	switch v := userVal.(type) {
	case uuid.UUID:
		userUUID = v
	case string:
		var err error
		userUUID, err = uuid.Parse(v)
		if err != nil {
			h.Log.Errorf("[UpdatePasswordHandler] Invalid userID format in context: %v", err)
			return exception.NewBadRequestError("Invalid user ID format")
		}
	default:
		h.Log.Errorf("[UpdatePasswordHandler] Unexpected userID type in context: %T", v)
		return exception.NewBadRequestError("Invalid user ID format")
	}

	var req UpdatePasswordRequest
	if err := utils.BodyParser(c, &req); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	err := h.Service.UpdatePassword(ctx, userUUID, req)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrInvalidCredentials):
			return exception.NewBadRequestError("Invalid current password")
		case errors.Is(err, common.ErrNotFound):
			return exception.NewNotFoundError("user not found")
		default:
			h.Log.Errorf("[UpdatePasswordHandler] Failed to update password: %v", err)
			return err
		}
	}

	return common.Response(c, fiber.StatusOK, "password updated successfully", nil, nil)
}

// LoginHandler handles user authentication.
// @Summary      Login
// @Description  Authenticate user and return access/refresh tokens via cookies and response body (Roles: public)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "Login credentials"
// @Success      200 {object} common.JsonSuccess{data=LoginResponse} "login successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @Router       /auth/login [post]
func (h *Handler) Login(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	var req LoginRequest
	if err := utils.BodyParser(c, &req); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	resp, err := h.Service.Login(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			return exception.NewNotFoundError("user not found")
		case errors.Is(err, common.ErrInvalidCredentials):
			return exception.NewBadRequestError("Invalid username or password")
		default:
			h.Log.Errorf("[LoginHandler] Failed to login: %v", err)
			return err
		}
	}

	cookie := &fiber.Cookie{
		Name:     "access_token",
		Value:    resp.Token,
		Path:     "/",
		Domain:   h.cfg.Server.CookieDomain,
		Expires:  resp.ExpiredAt,
		MaxAge:   int(time.Until(resp.ExpiredAt).Seconds()),
		HTTPOnly: true,
		Secure:   h.cfg.Server.Env == "production",
		SameSite: func() string {
			if h.cfg.Server.Env == "production" {
				return fiber.CookieSameSiteNoneMode
			}
			return fiber.CookieSameSiteLaxMode
		}(),
	}

	refreshCookie := &fiber.Cookie{
		Name:     "refresh_token",
		Value:    resp.RefreshToken,
		Path:     "/",
		Domain:   h.cfg.Server.CookieDomain,
		Expires:  time.Now().Add(h.cfg.JWT.RefreshTokenDuration),
		MaxAge:   int(h.cfg.JWT.RefreshTokenDuration.Seconds()),
		HTTPOnly: true,
		Secure:   h.cfg.Server.Env == "production",
		SameSite: func() string {
			if h.cfg.Server.Env == "production" {
				return fiber.CookieSameSiteNoneMode
			}
			return fiber.CookieSameSiteLaxMode
		}(),
	}

	if h.cfg.Server.WebFrontendCrossOrigin {
		cookie.SameSite = fiber.CookieSameSiteNoneMode
		cookie.Secure = true
		refreshCookie.SameSite = fiber.CookieSameSiteNoneMode
		refreshCookie.Secure = true
	}
	c.Cookie(cookie)
	c.Cookie(refreshCookie)

	return common.Response(c, fiber.StatusOK, "login successfully", LoginResponse{
		ExpiredAt:    resp.ExpiredAt,
		Token:        resp.Token,
		RefreshToken: resp.RefreshToken,
		Profile:      resp.Profile,
	}, nil)
}

// LogoutHandler invalidates the current user session by clearing cookies.
// @Summary      Logout
// @Description  Clear access and refresh token cookies (Roles: authenticated)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      200 {object} common.JsonSuccess{data=nil} "successfully logged out"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin", "manager", "cashier"]
// @Router       /auth/logout [post]
func (h *Handler) Logout(c fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.Server.CookieDomain,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   h.cfg.Server.Env == "production",
		SameSite: fiber.CookieSameSiteLaxMode,
	})
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		Domain:   h.cfg.Server.CookieDomain,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HTTPOnly: true,
		Secure:   h.cfg.Server.Env == "production",
		SameSite: fiber.CookieSameSiteLaxMode,
	})

	return common.Response(c, fiber.StatusOK, "logout successfully", nil, nil)
}

// ProfileHandler retrieves the profile of the currently authenticated user.
// @Summary      Get current profile
// @Description  Get detailed profile information for the authenticated user session (Roles: authenticated)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      200 {object} common.JsonSuccess{data=ProfileResponse} "profile retrieved successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin", "manager", "cashier"]
// @Router       /auth/me [get]
func (h *Handler) Profile(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	var userUUID uuid.UUID
	userVal := c.Locals("user_id")
	if userVal == nil {
		h.Log.Errorf("[ProfileHandler] Failed to get userID from context")
		return exception.NewBadRequestError("No user id in context")
	}
	switch v := userVal.(type) {
	case uuid.UUID:
		userUUID = v
	case string:
		var err error
		userUUID, err = uuid.Parse(v)
		if err != nil {
			h.Log.Errorf("[ProfileHandler] Invalid userID format in context: %v", err)
			return exception.NewBadRequestError("Invalid user id format")
		}
	default:
		h.Log.Errorf("[ProfileHandler] Unexpected userID type in context: %T", v)
		return exception.NewBadRequestError("Invalid user id type")
	}

	response, err := h.Service.Profile(ctx, userUUID)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			return exception.NewNotFoundError("User not found")
		case errors.Is(err, common.ErrAvatarNotFound):
			return exception.NewNotFoundError("Avatar not found")
		default:
			h.Log.Errorf("[ProfileHandler] Failed to get user profile: %v", err)
			return err
		}
	}

	return common.Response(c, fiber.StatusOK, "profile successfully", response, nil)

}

// AddUserHandler creates a new user via the admin auth endpoint.
// @Summary      Add new user
// @Description  Register a new user with a specific role (Roles: admin)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "New user details"
// @Success      200 {object} common.JsonSuccess{data=ProfileResponse} "registered successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin"]
// @Router       /auth/register [post]
func (h *Handler) Register(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	var req RegisterRequest
	if err := utils.BodyParser(c, &req); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	currentRoleVal := c.Locals("role")
	currentRole, ok := currentRoleVal.(middleware.UserRole)
	if !ok {
		return exception.NewForbiddenError("Invalid current user role")
	}

	if middleware.RoleLevel[middleware.UserRole(req.Role)] >= middleware.RoleLevel[currentRole] {
		return exception.NewForbiddenError("Cannot assign a role equal to or higher than your own")
	}

	resp, err := h.Service.Register(ctx, req)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrUserExists):
			return exception.NewBadRequestError("User already exists")
		case errors.Is(err, common.ErrUsernameExists):
			return exception.NewBadRequestError("Username already exists")
		case errors.Is(err, common.ErrEmailExists):
			return exception.NewBadRequestError("Email already exists")
		default:
			h.Log.Errorf("[RegisterHandler] Failed to register user: %v", err)
			return err
		}
	}

	return common.Response(c, fiber.StatusOK, "register successfully", resp, nil)
}

// UpdateAvatarHandler updates the avatar of the currently authenticated user.
// @Summary      Update avatar
// @Description  Upload and update the profile picture for the current user (Roles: authenticated)
// @Tags         Auth
// @Accept       multipart/form-data
// @Produce      json
// @Param        avatar formData file true "Avatar image file"
// @Success      200 {object} common.JsonSuccess{data=ProfileResponse} "avatar updated successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin", "manager", "cashier"]
// @Router       /auth/me/avatar [put]
func (h *Handler) UpdateAvatar(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	var userUUID uuid.UUID
	userVal := c.Locals("user_id")
	if userVal == nil {
		h.Log.Errorf("[UpdateAvatarHandler] Failed to get userID from context")
		return exception.NewBadRequestError("No user ID in context")
	}
	switch v := userVal.(type) {
	case uuid.UUID:
		userUUID = v
	case string:
		var err error
		userUUID, err = uuid.Parse(v)
		if err != nil {
			h.Log.Errorf("[UpdateAvatarHandler] Invalid userID format in context: %v", err)
			return exception.NewBadRequestError("Invalid user ID format")
		}
	default:
		h.Log.Errorf("[UpdateAvatarHandler] Unexpected userID type in context: %T", v)
		return exception.NewBadRequestError("Invalid user ID type")
	}

	file, err := c.FormFile("avatar")
	if err != nil {
		h.Log.Errorf("[UpdateAvatarHandler] Failed to get avatar file: %v", err)
		return exception.NewBadRequestError("Failed to upload avatar")
	}

	fileData, err := file.Open()
	if err != nil {
		h.Log.Errorf("[UpdateAvatarHandler] Failed to open avatar file: %v", err)
		return exception.NewBadRequestError("Failed to process avatar file")
	}

	defer func(fileData multipart.File) {
		err := fileData.Close()
		if err != nil {
			h.Log.Errorf("[UpdateAvatarHandler] Failed to close avatar file: %v", err)
		}
	}(fileData)

	data, err := io.ReadAll(fileData)
	if err != nil {
		h.Log.Errorf("[UpdateAvatarHandler] Failed to read avatar file: %v", err)
		return exception.NewBadRequestError("Failed to read avatar file")
	}

	response, err := h.Service.UploadAvatar(ctx, userUUID, data)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrFileTooLarge):
			return exception.NewBadRequestError("File size exceeds the maximum limit")
		case errors.Is(err, common.ErrFileTypeNotSupported):
			return exception.NewBadRequestError("File type is not supported")
		case errors.Is(err, common.ErrImageNotSquare):
			return exception.NewBadRequestError("Image must be square")
		case errors.Is(err, common.ErrImageTooSmall):
			return exception.NewBadRequestError("Image dimensions are too small, must be at least 300x300 pixels")
		case errors.Is(err, common.ErrImageProcessingFailed):
			return exception.NewBadRequestError("Image processing failed")
		case errors.Is(err, common.ErrUploadFailed):
			return exception.NewBadRequestError("File upload failed")

		default:
			h.Log.Errorf("UpdateAvatarHandler | Failed to upload avatar: %v", err)
			return err
		}

	}

	return common.Response(c, fiber.StatusOK, "avatar updated successfully", response, nil)
}

// RefreshHandler refreshes the access token using the refresh token cookie.
// @Summary      Refresh token
// @Description  Issue a new access token using a valid refresh token cookie (Roles: public/authenticated)
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Success      200 {object} common.JsonSuccess{data=LoginResponse} "token refreshed successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @Router       /auth/refresh [post]
func (h *Handler) Refresh(c fiber.Ctx) error {
	refreshToken := c.Cookies("refresh_token")
	if refreshToken == "" {
		return exception.NewUnauthorizedError("refresh token missing")
	}

	resp, err := h.Service.RefreshToken(c.RequestCtx(), refreshToken)
	if err != nil {
		h.Log.Errorf("[RefreshHandler] Failed to refresh token: %v", err)
		return exception.NewUnauthorizedError("invalid or expired session")
	}

	cookie := &fiber.Cookie{
		Name:     "access_token",
		Value:    resp.Token,
		Path:     "/",
		Domain:   h.cfg.Server.CookieDomain,
		Expires:  resp.ExpiredAt,
		MaxAge:   int(time.Until(resp.ExpiredAt).Seconds()),
		HTTPOnly: true,
		Secure:   h.cfg.Server.Env == "production",
		SameSite: fiber.CookieSameSiteLaxMode,
	}

	refreshCookie := &fiber.Cookie{
		Name:     "refresh_token",
		Value:    resp.RefreshToken,
		Path:     "/",
		Domain:   h.cfg.Server.CookieDomain,
		Expires:  time.Now().Add(h.cfg.JWT.RefreshTokenDuration),
		MaxAge:   int(h.cfg.JWT.RefreshTokenDuration.Seconds()),
		HTTPOnly: true,
		Secure:   h.cfg.Server.Env == "production",
		SameSite: fiber.CookieSameSiteLaxMode,
	}

	if h.cfg.Server.WebFrontendCrossOrigin {
		cookie.SameSite = fiber.CookieSameSiteNoneMode
		cookie.Secure = true
		refreshCookie.SameSite = fiber.CookieSameSiteNoneMode
		refreshCookie.Secure = true
	}
	c.Cookie(cookie)
	c.Cookie(refreshCookie)

	return common.Response(c, fiber.StatusOK, "token refreshed successfully", LoginResponse{
		ExpiredAt:    resp.ExpiredAt,
		Token:        resp.Token,
		RefreshToken: resp.RefreshToken,
		Profile:      resp.Profile,
	}, nil)
}
