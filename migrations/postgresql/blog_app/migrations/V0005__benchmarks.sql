-- Published snapshots of model measurements. The newest row is what the site shows.
CREATE TABLE benchmark_snapshots (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  snapshot JSONB NOT NULL,
  fetched_at TIMESTAMPTZ NOT NULL,
  source_hash TEXT NOT NULL,
  published_at TIMESTAMPTZ NOT NULL
);

-- The journal of hourly checks. alerted_at is the moment when the owner got a warning about this check.
CREATE TABLE benchmark_attempts (
  checked_at TIMESTAMPTZ PRIMARY KEY,
  status TEXT NOT NULL CHECK (status IN ('changed', 'unchanged', 'failed')),
  published BOOLEAN NOT NULL,
  last_published_at TIMESTAMPTZ,
  fetched_at TIMESTAMPTZ,
  families INTEGER NOT NULL,
  added JSONB NOT NULL,
  sources JSONB NOT NULL,
  error TEXT,
  alerted_at TIMESTAMPTZ
);
