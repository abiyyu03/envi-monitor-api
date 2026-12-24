-- One row per SENSOR_LOG_INTERVAL (default 30s) in which data arrived; no row
-- means the device sent nothing. Values are the mean of the valid readings in
-- that window. Only raw values are stored: dew point, absolute humidity and
-- mold index are computed when read, so a calibration offset or a formula
-- change can be applied to old data too.
CREATE TABLE IF NOT EXISTS sensor_readings (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- start of the window
    recorded_at     TIMESTAMPTZ      NOT NULL,
    -- NULL when that sensor had no valid reading in the window
    temperature     DOUBLE PRECISION,
    humidity        DOUBLE PRECISION,
    air_quality_ppm DOUBLE PRECISION,
    -- messages received in the window, valid or not
    samples         INTEGER          NOT NULL,
    -- distinct faults seen in the window, e.g. 'humidity reading missing'; NULL when none
    fault           TEXT,

    -- same physical ranges as sanitizeReading, as a last guard against bugs
    CONSTRAINT sensor_readings_temperature_range CHECK (temperature BETWEEN -40 AND 125),
    CONSTRAINT sensor_readings_humidity_range    CHECK (humidity BETWEEN 0 AND 100),
    CONSTRAINT sensor_readings_air_quality_range CHECK (air_quality_ppm >= 0),
    CONSTRAINT sensor_readings_samples_positive  CHECK (samples > 0)
);

-- every query is a time range: history buckets, mold index, retention cleanup
CREATE INDEX IF NOT EXISTS sensor_readings_recorded_at_idx
    ON sensor_readings (recorded_at);
