package middleware

import (
	"fibo/internal/common"
	"fibo/internal/exception"
	"fibo/pkg/logger"
	"fibo/pkg/utils"
	"github.com/gofiber/fiber/v3"
)

func AuthMiddleware(tokenManager utils.Manager, log logger.ILogger) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := c.Cookies("access_token")
		if token == "" {
			log.Warnf("unauthorized access attempt: no token provided")
			return exception.NewUnauthorizedError("unauthorized access attempt: no token provided")
		}

		claims, err := tokenManager.VerifyToken(token)
		if err != nil {
			log.Warnf("unauthorized access attempt: invalid token - %v", err)
			return exception.NewUnauthorizedError(err)
		}
		c.Locals("user", claims.Username)
		c.Locals("role", UserRole(claims.Role))
		c.Locals("email", claims.Email)
		c.Locals("user_id", claims.UserID)

		log.Infof("current user is %v, role is %v, email is %v, user ID is %v", claims.Username, claims.Role, claims.Email, claims.UserID)

		c.RequestCtx().SetUserValue(common.UserIDKey, claims.UserID)

		return c.Next()
	}
}
