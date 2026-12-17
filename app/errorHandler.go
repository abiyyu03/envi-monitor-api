package main

import (
	"errors"

	"go-projects/envi-monitor/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

func errorHandler(ctx *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := err.Error()

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code = fiberErr.Code
	}

	if code >= fiber.StatusInternalServerError {
		logger.Error("request failed",
			"method", ctx.Method(),
			"path", ctx.Path(),
			"status", code,
			"error", err,
		)
		// Keep internal details (DB, cache, etc.) out of the response.
		message = fiber.ErrInternalServerError.Message
	}

	return ctx.Status(code).JSON(fiber.Map{
		"message": message,
		"status":  code,
		"data":    nil,
		"error":   message,
	})
}
