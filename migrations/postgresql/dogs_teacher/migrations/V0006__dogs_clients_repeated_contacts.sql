-- One person may be several clients: a booking joins an existing one only with the token of this client.
-- No query looks for a client by the phone alone, so the phone needs no index instead of the constraint.
ALTER TABLE dogs_clients DROP CONSTRAINT IF EXISTS dogs_clients_phone_normalized_key;

-- One Telegram account gets messages about all clients that it is linked to. The bot finds them by this column.
ALTER TABLE dogs_clients DROP CONSTRAINT IF EXISTS dogs_clients_telegram_user_id_key;
CREATE INDEX IF NOT EXISTS dogs_clients_telegram_user_id_idx ON dogs_clients (telegram_user_id);
