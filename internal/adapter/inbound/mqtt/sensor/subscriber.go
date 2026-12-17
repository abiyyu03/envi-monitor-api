package sensor

import (
	"go-projects/envi-monitor/internal/service"
	"go-projects/envi-monitor/pkg"
)

type Subscriber struct {
	client  *pkg.MQTT
	service service.Service
}

func New(pkg pkg.Package, svc service.Service) *Subscriber {
	return &Subscriber{
		client:  pkg.MQTT,
		service: svc,
	}
}
