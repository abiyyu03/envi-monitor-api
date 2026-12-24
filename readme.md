# Go Implementation Hexagonal Architecture

## how to install 
Clone this repository first, then
```
go mod tidy
```

## how to run 
```
go run app/main.go
```
## sensor health

`GET /sensors` returns the latest reading plus its health. A value is `null` when that
sensor failed to read (sent `null` or an impossible value) in the latest message;
`updated_at` is `null` until the first reading arrives.

`dew_point` (°C) and `absolute_humidity` (g/m³) are computed from temperature and
humidity, and are `null` when either is. Absolute humidity only moves when water is
actually added or removed (shower, cooking, open window), not when the room just warms
up; a surface colder than `dew_point` collects condensation.

| `status`  | `reason`                     | meaning                                                        |
|-----------|------------------------------|----------------------------------------------------------------|
| `online`  |                              | data arrived within `SENSOR_OFFLINE_TIMEOUT` and was valid     |
| `fault`   | e.g. `air quality reading missing` | the device is alive but one or more sensors sent null or impossible values |
| `offline` | `disconnected`               | the broker published the device's Last Will (connection dropped) |
| `offline` | `timeout`                    | no data for longer than `SENSOR_OFFLINE_TIMEOUT`               |

Status changes are also logged within a second (`sensor is not healthy` / `sensor is online`).

### what the device firmware should do

- Publish readings to `sensor/data`; send `null` for a value the sensor failed to read.
- Set a Last Will on `sensor/status`, payload `offline`, QoS 1, retained.
- After every connect, publish `online` to `sensor/status`, QoS 1, retained.
- Keep the MQTT keep-alive short (e.g. 5–10 s): the broker sends the Last Will about 1.5× keep-alive after the device goes silent.

Without the Last Will, outages are still detected through the timeout, just more slowly.

## reading log

Readings are also logged to Postgres table `sensor_readings`, one row per
`SENSOR_LOG_INTERVAL` (default `30s`) with the mean of the valid readings in that
window, how many messages arrived (`samples`), and any faults. No row means the device
sent nothing in that window. Only raw values are stored; derived values are computed
when read.

Create the table before starting the app:

```
psql -f migration/000001_create_sensor_readings.up.sql
```
