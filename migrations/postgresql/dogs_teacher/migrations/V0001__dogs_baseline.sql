
  CREATE TABLE IF NOT EXISTS dogs_clients (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    phone TEXT NOT NULL,
    phone_normalized TEXT NOT NULL UNIQUE,
    email TEXT,
    access_token TEXT NOT NULL UNIQUE,
    telegram_user_id TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
  );

  CREATE TABLE IF NOT EXISTS dogs_booking_slots (
    id TEXT PRIMARY KEY,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at)
  );

  CREATE INDEX IF NOT EXISTS dogs_booking_slots_active_starts_at_idx
    ON dogs_booking_slots (is_active, starts_at);

  CREATE TABLE IF NOT EXISTS dogs_booking_requests (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL REFERENCES dogs_clients(id) ON DELETE CASCADE,
    slot_id TEXT NOT NULL REFERENCES dogs_booking_slots(id) ON DELETE CASCADE,
    service_id TEXT NOT NULL,
    dog TEXT NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'declined', 'cancelled')),
    source TEXT NOT NULL DEFAULT 'site' CHECK (source IN ('site', 'telegram')),
    personal_data_consent_at TIMESTAMPTZ,
    personal_data_consent_version TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
  );

  CREATE INDEX IF NOT EXISTS dogs_booking_requests_client_id_idx
    ON dogs_booking_requests (client_id);
  CREATE INDEX IF NOT EXISTS dogs_booking_requests_status_idx
    ON dogs_booking_requests (status);
  CREATE INDEX IF NOT EXISTS dogs_booking_requests_slot_id_idx
    ON dogs_booking_requests (slot_id);
  CREATE UNIQUE INDEX IF NOT EXISTS dogs_booking_requests_active_slot_unique
    ON dogs_booking_requests (slot_id)
    WHERE status IN ('pending', 'confirmed');

  CREATE TABLE IF NOT EXISTS dogs_push_subscriptions (
    id TEXT PRIMARY KEY,
    client_id TEXT NOT NULL REFERENCES dogs_clients(id) ON DELETE CASCADE,
    endpoint TEXT NOT NULL UNIQUE,
    p256dh TEXT NOT NULL,
    auth TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
  );

  CREATE INDEX IF NOT EXISTS dogs_push_subscriptions_client_id_idx
    ON dogs_push_subscriptions (client_id);
