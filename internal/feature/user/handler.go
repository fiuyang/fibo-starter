package user

import (
	"errors"
	"fibo/internal/common"
	"fibo/internal/exception"
	"fibo/internal/repository"
	"fibo/pkg/logger"
	"fibo/pkg/utils"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type IUserHandler interface {
	GetAllPaging(c fiber.Ctx) error
	Create(c fiber.Ctx) error
	GetByID(c fiber.Ctx) error
	Update(c fiber.Ctx) error
	ToggleStatus(c fiber.Ctx) error
	Delete(c fiber.Ctx) error
}

type Handler struct {
	service IUserService
	log     logger.ILogger
}

func NewUserHandler(service IUserService, log logger.ILogger) IUserHandler {
	return &Handler{
		service: service,
		log:     log,
	}
}

// DeleteUserHandler handles the request to delete a user by ID
// @Summary      Delete user
// @Description  Hard delete a user from the system by their ID (Roles: admin)
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id path string true "User ID" Format(uuid)
// @Success      200 {object} common.JsonSuccess{data=nil} "user deleted successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin"]
// @Security Bearer
// @Router       /users/{id} [delete]
func (h *Handler) Delete(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	idParsed, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return exception.NewBadRequestError("Invalid user ID format")
	}

	if err := h.service.Delete(ctx, idParsed); err != nil {
		if errors.Is(err, common.ErrNotFound) {
			return exception.NewNotFoundError("User not found")
		}
		h.log.Errorf("[DeleteUserHandler] Failed to delete user: %v", err)
		return exception.NewInternalServerError(err.Error())
	}

	return common.Response(c, fiber.StatusOK, "user deleted successfully", nil, nil)
}

// GetAllUsersHandler handles the request to get all users
// @Summary      Get all users
// @Description  Retrieve a list of users with pagination, filtering, and sorting (Roles: admin, manager, cashier)
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        page      query int     false "Page number (default 1)" default(1)
// @Param        limit     query int     false "Items per page (default 10)" default(10)
// @Param        search    query string  false "Search by username or email"
// @Param        role      query string  false "Filter by User Role" Enums(admin, cashier, manager)
// @Param        is_active query boolean false "Filter by Active Status"
// @Param        status    query string  false "Filter by Account Status" Enums(active, deleted, all)
// @Param        sortBy    query string  false "Sort by column" Enums(created_at, username)
// @Param        sortOrder query string  false "Sort direction" Enums(asc, desc)
// @Success      200 {object} common.JsonPaging{data=[]ProfileResponse}
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin", "manager", "cashier"]
// @Security Bearer
// @Router       /users [get]
func (h *Handler) GetAllPaging(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	var params UsersRequest
	if err := utils.QueryParser(c, &params); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	response, err := h.service.GetAllPaging(ctx, params)
	if err != nil {
		h.log.Errorf("[GetAllUserPagingHandler] Failed to get users: %v", err)
		return exception.NewInternalServerError(err.Error())
	}

	return common.Response(c, fiber.StatusOK, "user retrieved successfully", response.Users, &response.Pagination)
}

// CreateUserHandler handles the request to create a new user
// @Summary      Create user
// @Description  Create a new user account (Roles: admin)
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        user body CreateUserRequest true "New user details"
// @Success      201 {object} common.JsonSuccess{data=ProfileResponse} "user created successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin"]
// @Security     Bearer
// @Router       /users [post]
func (h *Handler) Create(c fiber.Ctx) error {
	ctx := c.RequestCtx()
	req := new(CreateUserRequest)
	if err := utils.BodyParser(c, &req); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	user, err := h.service.Create(ctx, *req)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrUserExists):
			return exception.NewConflictError("User already exists")
		case errors.Is(err, common.ErrUsernameExists):
			return exception.NewConflictError("Username already exists")
		case errors.Is(err, common.ErrEmailExists):
			return exception.NewConflictError("Email already exists")
		default:
			return err
		}
	}

	return common.Response(c, fiber.StatusCreated, "user created successfully", user, nil)
}

// GetUserByIDHandler handles the request to get a user by ID
// @Summary      Get user by ID
// @Description  Retrieve detailed profile for a specific user by their ID (Roles: admin, manager)
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id path string true "User ID" Format(uuid)
// @Success      200 {object} common.JsonSuccess{data=ProfileResponse} "user retrieved successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin", "manager"]
// @Security Bearer
// @Router       /users/{id} [get]
func (h *Handler) GetByID(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	idParsed, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return exception.NewBadRequestError("Invalid user ID format")
	}

	user, err := h.service.GetByID(ctx, idParsed)
	if err != nil {
		if errors.Is(err, common.ErrNotFound) {
			return exception.NewNotFoundError("User not found")
		}
		h.log.Errorf("[GetUserByIDHandler] Failed to get user: %v", err)
		return exception.NewInternalServerError(err.Error())
	}

	return common.Response(c, fiber.StatusOK, "user retrieved successfully", user, nil)
}

// UpdateUserHandler handles the request to update a user by ID
// @Summary      Update user
// @Description  Update details of an existing user account (Roles: admin)
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id   path string true "User ID" Format(uuid)
// @Param        user body UpdateUserRequest true "User update details"
// @Success      200 {object} common.JsonSuccess{data=ProfileResponse} "user updated successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin"]
// @Security Bearer
// @Router       /users/{id} [put]
func (h *Handler) Update(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	idParsed, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return exception.NewBadRequestError("Invalid user ID format")
	}

	var req UpdateUserRequest
	if err := utils.BodyParser(c, &req); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	if req.Role != nil && c.Locals("role") != repository.UserRoleAdmin {
		return exception.NewForbiddenError("You are not authorized to change user roles")
	}

	user, err := h.service.Update(ctx, idParsed, req)
	if err != nil {
		switch {
		case errors.Is(err, common.ErrNotFound):
			return exception.NewNotFoundError("User not found")
		case errors.Is(err, common.ErrUsernameExists):
			return exception.NewConflictError("Username already exists")
		case errors.Is(err, common.ErrEmailExists):
			return exception.NewConflictError("Email already exists")
		default:
			h.log.Errorf("[UpdateUserHandler] Failed to update user: %v", err)
			return err
		}
	}

	return common.Response(c, fiber.StatusOK, "user updated successfully", user, nil)
}

// ToggleUserStatusHandler handles the request to toggle a user's active status
// @Summary      Toggle user status
// @Description  Toggle the is_active status of a user (Roles: admin)
// @Tags         Users
// @Accept       json
// @Produce      json
// @Param        id path string true "User ID" Format(uuid)
// @Success      200 {object} common.JsonSuccess{data=nil} "user status toggled successfully"
// @Failure      401 {object} common.JsonUnauthorized
// @Failure      400 {object} common.JsonBadRequest
// @Failure      400 {object} common.JsonValidation
// @Failure      403 {object} common.JsonForbidden
// @Failure      404 {object} common.JsonNotFound
// @Failure      409 {object} common.JsonConflict
// @Failure      500 {object} common.JsonInternalServer
// @x-roles      ["admin"]
// @Security Bearer
// @Router       /users/{id}/toggle-status [post]
func (h *Handler) ToggleStatus(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	idParsed, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return exception.NewBadRequestError("Invalid user ID format")
	}

	if err := h.service.ToggleStatus(ctx, idParsed); err != nil {
		if errors.Is(err, common.ErrNotFound) {
			return exception.NewNotFoundError("User not found")
		}
		h.log.Errorf("[ToggleUserStatusHandler] Failed to toggle user status: %v", err)
		return exception.NewInternalServerError(err.Error())
	}

	return common.Response(c, fiber.StatusOK, "user status toggled successfully", nil, nil)
}
