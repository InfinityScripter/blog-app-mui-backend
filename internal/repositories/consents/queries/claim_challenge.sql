UPDATE oauth_consent_challenges
SET claim_id = @claim_id, claim_expires_at = @claim_expires_at
WHERE token_hash = @token_hash
  AND expires_at > NOW()
  AND (claim_expires_at IS NULL OR claim_expires_at <= NOW())
