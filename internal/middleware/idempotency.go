package middleware

import (
	"time"

	"fibo/internal/exception"
	"fibo/pkg/cache"

	"github.com/gofiber/fiber/v3"
)

func RequireIdempotencyKey() fiber.Handler {
	return func(c fiber.Ctx) error {
		if c.Get("X-Idempotency-Key") == "" {
			return exception.NewBadRequestError("X-Idempotency-Key header is required for this request")
		}
		return c.Next()
	}
}

func Idempotency(cCache cache.Cache) fiber.Handler {
	return func(c fiber.Ctx) error {
		method := c.Method()
		if method == fiber.MethodGet || method == fiber.MethodHead || method == fiber.MethodOptions {
			return c.Next()
		}

		key := c.Get("X-Idempotency-Key")
		if key == "" {
			return c.Next()
		}

		cacheKey := "idempotency:" + key

		exists, err := cCache.Exists(cacheKey)
		if err != nil {
			return c.Next()
		}

		if exists {
			return exception.NewConflictError("Request is already being processed or has been processed")
		}

		if err := cCache.Set(cacheKey, []byte(time.Now().Format(time.RFC3339)), 24*time.Hour); err != nil {
			return c.Next()
		}

		if err := c.Next(); err != nil {
			return err
		}

		if c.Response().StatusCode() >= 500 {
			err := cCache.Delete(cacheKey)
			if err != nil {
				return err
			}
		}

		return nil
	}
}
