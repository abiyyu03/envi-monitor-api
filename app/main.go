package main

import (
	"go-projects/envi-monitor/config"
	"go-projects/envi-monitor/internal/adapter/inbound/mqtt"
	"go-projects/envi-monitor/internal/adapter/inbound/rest"
	"go-projects/envi-monitor/pkg"
	"go-projects/envi-monitor/pkg/di"

	"github.com/gofiber/fiber/v2"
)

func main() {
	var app = fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	container, err := di.Container()
	if err != nil {
		panic(err)
	}

	err = container.Invoke(func(pkg pkg.Package, restIb rest.Inbound, mqttIb mqtt.Inbound) error {
		corsCfg, err := config.LoadCORSConfig()
		if err != nil {
			return err
		}
		app.Use(rest.CORSMiddleware(corsCfg))

		restIb.ApiRoutes(app)

		// start subscribers
		mqttIb.Sensor.SubSensorData()

		return app.Listen(":8080")
	})
	if err != nil {
		panic(err)
	}
}
