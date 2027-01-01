
      ALTER TABLE dogs_booking_requests ADD COLUMN IF NOT EXISTS personal_data_consent_at TIMESTAMPTZ;
      ALTER TABLE dogs_booking_requests ADD COLUMN IF NOT EXISTS personal_data_consent_version TEXT;
    