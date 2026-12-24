package sensor

import (
	"go-projects/envi-monitor/internal/adapter/inbound/rest/sensor/entity"
	sensorEntity "go-projects/envi-monitor/internal/service/entity/sensor"

	"github.com/gofiber/fiber/v2"
)

// DeleteSensorLogs handles DELETE /sensors/logs with a JSON body of either
// {"ids": [1, 2, 3]} or {"all": true}.
func (h *Handler) DeleteSensorLogs(fctx *fiber.Ctx) error {
	var req sensorEntity.DeleteSensorLogsRequest
	if err := fctx.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, `body must be JSON: {"ids": [1, 2]} or {"all": true}`)
	}

	result, err := h.Service.Sensor.DeleteSensorLogs(fctx.UserContext(), req)
	if err != nil {
		return toHTTPError(err)
	}

	var response entity.BaseResponse
	return fctx.Status(fiber.StatusOK).JSON(response.ToResponse(
		"Sensor logs deleted successfully",
		fiber.StatusOK,
		result,
		nil,
	))
}
