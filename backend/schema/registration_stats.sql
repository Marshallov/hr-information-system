-- Existing installations only. All invitations issued by the previous version
-- expired exactly 24 hours after issuance.
ALTER TABLE users ADD COLUMN IF NOT EXISTS registration_wait interval
    CHECK (registration_wait >= interval '0');
ALTER TABLE invitations ADD COLUMN IF NOT EXISTS issued_at timestamptz;
UPDATE invitations SET issued_at = expires_at - interval '24 hours' WHERE issued_at IS NULL;
ALTER TABLE invitations ALTER COLUMN issued_at SET DEFAULT now(),
                        ALTER COLUMN issued_at SET NOT NULL;
