DELETE FROM oauth_consent_challenges
WHERE expires_at <= NOW()
