SELECT EXISTS (SELECT 1 FROM oauth_consent_challenges WHERE token_hash = @token_hash AND expires_at > NOW())
