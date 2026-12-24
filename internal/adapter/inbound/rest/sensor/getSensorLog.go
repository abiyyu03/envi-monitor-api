package sensor

import (
	"strconv"

	"go-projects/envi-monitor/internal/adapter/inbound/rest/sensor/entity"

	"github.com/gofiber/fiber/v2"
)

// GetSensorLog handles GET /sensors/logs/:id, one logged row by its id.
func (h *Handler) GetSensorLog(fctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(fctx.Params("id"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "id must be a whole number, got "+strconv.Quote(fctx.Params("id")))
	}

	result, err := h.Service.Sensor.GetSensorLog(fctx.UserContext(), id)
	if err != nil {
		return toHTTPError(err)
	}

	var response entity.BaseResponse
	return fctx.Status(fiber.StatusOK).JSON(response.ToResponse(
		"Sensor log retrieved successfully",
		fiber.StatusOK,
		result,
		nil,
	))
}
