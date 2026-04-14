-- Postgres schema for the Neurosity Go SDK mirror.
-- Applied once before enabling SDKOptions.MirrorDSN.
--
-- The mirror is append-only: the SDK NEVER reads from these tables; they are
-- a local history sink for analysis/backtesting.

CREATE TABLE IF NOT EXISTS devices (
    device_id       TEXT PRIMARY KEY,
    nickname        TEXT,
    channel_names   TEXT[] NOT NULL DEFAULT '{}',
    channels        INT,
    sampling_rate   DOUBLE PRECISION,
    model           TEXT,
    model_version   TEXT,
    os_version      TEXT,
    first_seen_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS statuses (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    battery         DOUBLE PRECISION,
    charging        BOOLEAN,
    state           TEXT,
    sleep_mode      BOOLEAN,
    sleep_reason    TEXT,
    last_heartbeat  BIGINT,
    ssid            TEXT
);
CREATE INDEX IF NOT EXISTS idx_statuses_device_time ON statuses(device_id, recorded_at DESC);

-- Brainwaves epochs: one row per epoch. Data is stored channel-major as
-- float8[][] since Postgres arrays handle it cleanly. For very high rates
-- (>100 epochs/sec) switch to a TimescaleDB hypertable.
CREATE TABLE IF NOT EXISTS brainwaves_epochs (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    label           TEXT NOT NULL,                    -- "raw" | "rawUnfiltered"
    start_time      BIGINT,
    sampling_rate   DOUBLE PRECISION,
    notch_frequency TEXT,
    channel_names   TEXT[] NOT NULL,
    data            DOUBLE PRECISION[][]              -- channels × samples
);
CREATE INDEX IF NOT EXISTS idx_brainwaves_device_time ON brainwaves_epochs(device_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS psd (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    freqs           DOUBLE PRECISION[],
    psd             DOUBLE PRECISION[][],
    channel_names   TEXT[],
    sampling_rate   DOUBLE PRECISION,
    notch_frequency TEXT
);
CREATE INDEX IF NOT EXISTS idx_psd_device_time ON psd(device_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS power_by_band (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    gamma           DOUBLE PRECISION[],
    beta            DOUBLE PRECISION[],
    alpha           DOUBLE PRECISION[],
    theta           DOUBLE PRECISION[],
    delta           DOUBLE PRECISION[],
    channel_names   TEXT[]
);
CREATE INDEX IF NOT EXISTS idx_pbb_device_time ON power_by_band(device_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS focus (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    probability     DOUBLE PRECISION,
    device_timestamp BIGINT
);
CREATE INDEX IF NOT EXISTS idx_focus_device_time ON focus(device_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS calm (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    probability     DOUBLE PRECISION,
    device_timestamp BIGINT
);
CREATE INDEX IF NOT EXISTS idx_calm_device_time ON calm(device_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS accelerometer (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    device_timestamp BIGINT,
    acceleration   DOUBLE PRECISION,
    inclination    DOUBLE PRECISION,
    orientation    DOUBLE PRECISION,
    pitch          DOUBLE PRECISION,
    roll           DOUBLE PRECISION,
    x              DOUBLE PRECISION,
    y              DOUBLE PRECISION,
    z              DOUBLE PRECISION
);

CREATE TABLE IF NOT EXISTS actions (
    id              BIGSERIAL PRIMARY KEY,
    device_id       TEXT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    command         TEXT NOT NULL,
    action          TEXT NOT NULL,
    message         JSONB,
    response_ok     BOOLEAN,
    response_error  TEXT,
    response_message JSONB
);
