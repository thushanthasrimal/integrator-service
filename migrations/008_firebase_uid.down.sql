DROP INDEX IF EXISTS idx_users_firebase_uid;

ALTER TABLE users ALTER COLUMN firebase_uid TYPE VARCHAR(255);

ALTER TABLE users RENAME COLUMN firebase_uid TO cognito_sub;
