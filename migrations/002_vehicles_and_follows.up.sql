CREATE TABLE IF NOT EXISTS vehicles (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    brand               VARCHAR(100) NOT NULL,
    model               VARCHAR(100) NOT NULL,
    year                INT NOT NULL CHECK (year >= 1900 AND year <= 2100),
    chassis_no          VARCHAR(100),
    engine_no           VARCHAR(100),
    mileage             INT CHECK (mileage IS NULL OR mileage >= 0),
    description         TEXT,
    verification_status VARCHAR(50) NOT NULL DEFAULT 'UNVERIFIED',
    is_verified         BOOLEAN NOT NULL DEFAULT FALSE,
    verified_at         TIMESTAMPTZ,
    verified_expires_at TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_vehicles_chassis_no
    ON vehicles (chassis_no) WHERE chassis_no IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_vehicles_owner_id ON vehicles (owner_id);

CREATE TABLE IF NOT EXISTS vehicle_media (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id  UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    s3_key      TEXT NOT NULL,
    media_type  VARCHAR(20) NOT NULL CHECK (media_type IN ('photo', 'video')),
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vehicle_media_vehicle_id ON vehicle_media (vehicle_id);

CREATE TABLE IF NOT EXISTS vehicle_documents (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id  UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    doc_type    VARCHAR(50) NOT NULL,
    s3_key      TEXT NOT NULL,
    verified    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vehicle_documents_vehicle_id ON vehicle_documents (vehicle_id);

CREATE TABLE IF NOT EXISTS vehicle_modifications (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id    UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    title         VARCHAR(255) NOT NULL,
    description   TEXT,
    installed_at  DATE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_vehicle_modifications_vehicle_id ON vehicle_modifications (vehicle_id);

CREATE TABLE IF NOT EXISTS follows (
    follower_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    followable_type VARCHAR(20) NOT NULL CHECK (followable_type IN ('user', 'vehicle')),
    followable_id   UUID NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (follower_id, followable_type, followable_id)
);

CREATE INDEX IF NOT EXISTS idx_follows_followable ON follows (followable_type, followable_id);
