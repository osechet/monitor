-- Enable PostGIS.
CREATE EXTENSION IF NOT EXISTS postgis;

-- Current known state of each DAQ (one row per device).
CREATE TABLE IF NOT EXISTS daqs (
    id        TEXT PRIMARY KEY,
    type      TEXT NOT NULL,
    position  geography(Point, 4326) NOT NULL,
    last_seen TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_daqs_position ON daqs USING GIST (position);

-- Full history of readings received from DAQs. "data" holds the
-- type-specific payload (e.g. {"temperature_c": 21.4, "humidity": 55}).
CREATE TABLE IF NOT EXISTS readings (
    id        BIGSERIAL PRIMARY KEY,
    daq_id    TEXT NOT NULL REFERENCES daqs(id) ON DELETE CASCADE,
    type      TEXT NOT NULL,
    position  geography(Point, 4326) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,
    data      JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_readings_daq_id_timestamp ON readings (daq_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_readings_position ON readings USING GIST (position);
