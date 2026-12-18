package sensor

import (
	"context"
	"time"

	outboundEntity "go-projects/envi-monitor/internal/adapter/outbound/entity"
)

// sensorHealthKey is a hash, so the data and status subscribers can each
// write their own fields without overwriting the other's.
const sensorHealthKey = "sensor:health"

const (
	fieldLastSeen     = "last_seen"
	fieldFault        = "fault"
	fieldConnection   = "connection"
	fieldConnectionAt = "connection_at"
)

// MarkSeen records that a data message arrived at the given time. An empty
// fault clears the previous one.
func (c sensorCache) MarkSeen(ctx context.Context, at time.Time, fault string) error {
	return c.pkg.Cache.Client.HSet(ctx, sensorHealthKey,
		fieldLastSeen, at.Format(time.RFC3339Nano),
		fieldFault, fault,
	).Err()
}

func (c sensorCache) SetConnection(ctx context.Context, state string, at time.Time) error {
	return c.pkg.Cache.Client.HSet(ctx, sensorHealthKey,
		fieldConnection, state,
		fieldConnectionAt, at.Format(time.RFC3339Nano),
	).Err()
}

func (c sensorCache) GetSensorHealth(ctx context.Context) (outboundEntity.SensorHealth, error) {
	fields, err := c.pkg.Cache.Client.HGetAll(ctx, sensorHealthKey).Result()
	if err != nil {
		return outboundEntity.SensorHealth{}, err
	}

	return outboundEntity.SensorHealth{
		LastSeen:     parseTime(fields[fieldLastSeen]),
		Fault:        fields[fieldFault],
		Connection:   fields[fieldConnection],
		ConnectionAt: parseTime(fields[fieldConnectionAt]),
	}, nil
}

// parseTime returns the zero time for a missing or malformed value.
func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

type ISensorHealth interface {
	MarkSeen(ctx context.Context, at time.Time, fault string) error
	SetConnection(ctx context.Context, state string, at time.Time) error
	GetSensorHealth(ctx context.Context) (outboundEntity.SensorHealth, error)
}
