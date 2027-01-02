DELETE FROM oauth_consent_challenges
WHERE token_hash = @token_hash AND claim_id = @claim_id
