package server

import (
	ws "fibo/internal/feature/websocket"
	"fibo/internal/middleware"
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
)

func SetupRoutes(app *App, container *AppContainer) {
	api := app.FiberApp.Group("/api/v1")
	api.Use(middleware.RateLimiter(app.RedisCache))
	authMiddleware := middleware.AuthMiddleware(app.JWT, app.Logger)

	api.Use("/ws", func(c fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	api.Get("/ws", authMiddleware, websocket.New(func(c *websocket.Conn) {
		client := ws.NewClient(container.WSHub, c)
		container.WSHub.Register(client)

		go client.WritePump()
		client.ReadPump()
	}))

	api.Post("/auth/login", container.AuthHandler.Login)
	api.Post("/auth/refresh", container.AuthHandler.Refresh)
	api.Get("/auth/me", authMiddleware, container.AuthHandler.Profile)
	api.Post("/auth/register", authMiddleware, middleware.RoleMiddleware(middleware.UserRoleAdmin), container.AuthHandler.Register)
	api.Put("/auth/me/avatar", authMiddleware, container.AuthHandler.UpdateAvatar)
	api.Put("/auth/me/password", authMiddleware, container.AuthHandler.UpdatePassword)
	api.Post("/auth/logout", authMiddleware, container.AuthHandler.Logout)

	api.Get("/users", authMiddleware, container.UserHandler.GetAllPaging)
	api.Post("/users", authMiddleware, container.UserHandler.Create)
	api.Get("/users/:id", authMiddleware, middleware.RoleMiddleware(middleware.UserRoleManager), container.UserHandler.GetByID)
	api.Put("/users/:id", authMiddleware, middleware.RoleMiddleware(middleware.UserRoleAdmin), container.UserHandler.Update)
	api.Post("/users/:id/toggle-status", authMiddleware, middleware.RoleMiddleware(middleware.UserRoleAdmin), container.UserHandler.ToggleStatus)
	api.Delete("/users/:id", authMiddleware, middleware.RoleMiddleware(middleware.UserRoleAdmin), container.UserHandler.Delete)

	api.Get("/activity-logs", authMiddleware, middleware.RoleMiddleware(middleware.UserRoleAdmin), container.ActivityLogHandler.GetAllPaging)
}
