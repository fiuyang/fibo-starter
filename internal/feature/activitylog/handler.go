package activitylog

import (
	"fibo/internal/common"
	"fibo/internal/exception"
	"fibo/pkg/logger"
	"fibo/pkg/utils"
	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service IActivityService
	log     logger.ILogger
}

func NewActivityLogHandler(service IActivityService, log logger.ILogger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}

// GetActivityLogs godoc
// @Summary      Get activity logs
// @Description  Get a list of activity logs with filtering and pagination (Roles: admin)
// @Tags         ActivityLogs
// @Accept       json
// @Produce      json
// @Param        page query int false "Page number" default(1)
// @Param        limit query int false "Items per page" default(10)
// @Param        search query string false "Search term"
// @Param        start_date query string false "Start date (YYYY-MM-DD)"
// @Param        end_date query string false "End date (YYYY-MM-DD)"
// @Param        user_id query string false "User ID" Format(uuid)
// @Param        entity_type query string false "Entity Type" Enums(PRODUCT, CATEGORY, PROMOTION, ORDER, USER)
// @Param        action_type query string false "Action Type" Enums(CREATE, UPDATE, DELETE, CANCEL, APPLY_PROMOTION, PROCESS_PAYMENT, REGISTER, UPDATE_PASSWORD, UPDATE_AVATAR, LOGIN_SUCCESS, LOGIN_FAILED)
// @Success      200 {object}  common.JsonPaging{data=[]ActivityLogResponse}
// @Failure      401 {object}  common.JsonUnauthorized
// @Failure      400 {object}  common.JsonBadRequest
// @Failure      400 {object}  common.JsonValidation
// @Failure      403 {object}  common.JsonForbidden
// @Failure      404 {object}  common.JsonNotFound
// @Failure      409 {object}  common.JsonConflict
// @Failure      500 {object}  common.JsonInternalServer
// @x-roles ["admin"]
// @Router       /activity-logs [get]
func (h *Handler) GetAllPaging(c fiber.Ctx) error {
	ctx := c.RequestCtx()

	var params GetActivityLogsRequest
	if err := utils.QueryParser(c, &params); err != nil {
		return exception.NewBadRequestError(err.Error())
	}

	result, err := h.service.GetAllPaging(ctx, params)
	if err != nil {
		h.log.Errorf("[GetActivityLogsHandler] %v", err)
		return err
	}

	return common.Response(c, fiber.StatusOK, "success", result.Logs, &result.Pagination)
}
