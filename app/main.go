package main

import (
	"context"

	"go-projects/envi-monitor/config"
	"go-projects/envi-monitor/internal/adapter/inbound/mqtt"
	"go-projects/envi-monitor/internal/adapter/inbound/rest"
	"go-projects/envi-monitor/internal/service"
	"go-projects/envi-monitor/pkg"
	"go-projects/envi-monitor/pkg/di"
	"go-projects/envi-monitor/pkg/logger"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.InitEnv()
	logger.Init()

	var app = fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
	})

	container, err := di.Container()
	if err != nil {
		logger.Fatal("failed to build dependency container", "error", err)
	}

	err = container.Invoke(func(pkg pkg.Package, restIb rest.Inbound, mqttIb mqtt.Inbound, svc service.Service) error {
		corsCfg, err := config.LoadCORSConfig()
		if err != nil {
			return err
		}
		app.Use(rest.CORSMiddleware(corsCfg))

		restIb.ApiRoutes(app)

		// start subscribers
		mqttIb.Sensor.SubSensorData()
		mqttIb.Sensor.SubSensorStatus()

		go svc.Sensor.MonitorHealth(context.Background())
		go svc.Sensor.RunReadingLog(context.Background())

		logger.Info("http server starting", "addr", ":8080")
		return app.Listen(":8080")
	})
	if err != nil {
		logger.Fatal("app exited with error", "error", err)
	}
}
