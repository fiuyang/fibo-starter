package utils

import "github.com/gofiber/fiber/v3"

func QueryParser[T any](c fiber.Ctx, out *T) error {
	return c.Bind().Query(out)
}

func BodyParser[T any](c fiber.Ctx, out *T) error {
	return c.Bind().Body(out)
}

func URIParser[T any](c fiber.Ctx, out *T) error {
	return c.Bind().URI(out)
}
