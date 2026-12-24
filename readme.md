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

## configuration

Settings are environment variables (see `.env.example`). For local development put
them in `.env`; variables already set in the environment take precedence.

The Docker image does not contain `.env`. Pass the settings when the container starts,
e.g. `docker run --env-file /etc/envi-monitor/.env ...` (in the deploy workflow this
goes into the `DOCKER_RUN_OPTS` secret). Docker reads that file literally: no quotes
around values, no `export`, comments only on their own lines.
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

### reading the log

`GET /sensors/logs` returns one page of the log, newest first. Every row also carries
`dew_point` and `absolute_humidity` computed from its averages.

| parameter | default | meaning |
|---|---|---|
| `from`, `to` | last 24h | RFC3339 range, `from` inclusive, `to` exclusive |
| `interval` | none | `5m`, `1h`, `1d`, ...: average into buckets (aligned to `DB_TIMEZONE`); omit for the logged rows, which carry an `id` |
| `has_fault` | | `true` only rows with a fault, `false` only rows without |
| `temperature_min`, `temperature_max`, `humidity_min`, `humidity_max` | | value filters, applied to rows before averaging |
| `sort` | `recorded_at` | `recorded_at`, `temperature`, `humidity`, `air_quality_ppm`, `samples` |
| `order` | `desc` | `asc` or `desc` |
| `page`, `page_size` | `1`, `50` | `page_size` at most 500 |

The response has `logs` and `pagination` (`page`, `page_size`, `total_items`, `total_pages`).
For a chart, use `interval` so the whole range fits in one page (24h at `5m` is 288 rows).

`GET /sensors/logs/:id` returns one logged row in the same shape, or 404 when the id
does not exist.

### clearing the log

`DELETE /sensors/logs` with a JSON body of `{"ids": [1, 2, 3]}` (ids from the logged rows)
or `{"all": true}`. The response says how many rows were deleted.

## migrations

The app applies pending migrations from `migration/` on startup (they are embedded in
the binary, so the Docker image and deploy need nothing extra). Applied versions are
tracked in `schema_migrations`; if a migration fails the app exits and the deploy health
check fails.

To add one, create the next pair, e.g. `migration/000002_add_device_id.up.sql` and
`migration/000002_add_device_id.down.sql`.

If a migration fails halfway, the version is marked dirty and the app refuses to start.
Fix the schema by hand, then mark the version as applied with the
[migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate):

```
migrate -path migration -database "pgx5://user:pass@host:5432/dbname" force <version>
```
