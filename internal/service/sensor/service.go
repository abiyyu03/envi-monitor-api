package sensor

import (
	"time"

	"go-projects/envi-monitor/config"
	"go-projects/envi-monitor/internal/adapter/outbound"
	"go-projects/envi-monitor/pkg"
)

type SensorService interface {
	IGetSensorData
	IStoreSensorData
	ISensorHealth
}

type service struct {
	outbound.Outbound
	cache          *pkg.Redis
	repository     *pkg.SQL
	offlineTimeout time.Duration
}

func New(
	outbound outbound.Outbound,
	pkg pkg.Package,
) SensorService {
	return &service{
		Outbound:       outbound,
		cache:          pkg.Cache,
		repository:     pkg.DB,
		offlineTimeout: config.LoadSensorConfig().OfflineTimeout,
	}
}
