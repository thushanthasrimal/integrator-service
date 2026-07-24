-- Phase 1: migrate Cognito subject to Firebase UID (idempotent for fresh installs).
DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM information_schema.columns
    WHERE table_name = 'users' AND column_name = 'cognito_sub'
  ) THEN
    ALTER TABLE users RENAME COLUMN cognito_sub TO firebase_uid;
  END IF;
END $$;

ALTER TABLE users ALTER COLUMN firebase_uid TYPE VARCHAR(128);

CREATE INDEX IF NOT EXISTS idx_users_firebase_uid ON users (firebase_uid);
