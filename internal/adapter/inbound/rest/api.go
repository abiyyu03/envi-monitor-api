package rest

import "github.com/gofiber/fiber/v2"

func (i Inbound) ApiRoutes(app *fiber.App) {
	app.Get("/health-check", func(ctx *fiber.Ctx) error {
		return ctx.SendString("OK LURD")
	})

	app.Get("/sensors", i.Sensor.GetSensorData)
	app.Get("/sensors/logs", i.Sensor.GetSensorLogs)
	app.Get("/sensors/logs/:id", i.Sensor.GetSensorLog)
	app.Delete("/sensors/logs", i.Sensor.DeleteSensorLogs)
}
