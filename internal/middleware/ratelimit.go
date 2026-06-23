package middleware

import (
	"fibo/pkg/cache"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"time"
)

func RateLimiter(c cache.Cache) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		Storage:    c,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP()
		},
	})
}
