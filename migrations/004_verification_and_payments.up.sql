CREATE TABLE IF NOT EXISTS inspection_centers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name             VARCHAR(255) NOT NULL,
    location         TEXT NOT NULL,
    latitude         DOUBLE PRECISION NOT NULL,
    longitude        DOUBLE PRECISION NOT NULL,
    rating           NUMERIC(3, 2) DEFAULT 0,
    verified_partner BOOLEAN NOT NULL DEFAULT FALSE,
    status           VARCHAR(30) NOT NULL DEFAULT 'ACTIVE'
        CHECK (status IN ('ACTIVE', 'INACTIVE')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inspection_centers_geo
    ON inspection_centers (latitude, longitude);

CREATE TABLE IF NOT EXISTS verification_requests (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id            UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    user_id               UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    inspection_center_id  UUID REFERENCES inspection_centers(id),
    inspection_date       DATE,
    report_document_s3    TEXT,
    inspection_images_s3  JSONB NOT NULL DEFAULT '[]',
    invoice_s3            TEXT,
    other_docs_s3         JSONB NOT NULL DEFAULT '[]',
    status                VARCHAR(40) NOT NULL DEFAULT 'PENDING_REVIEW'
        CHECK (status IN (
            'PENDING_REVIEW', 'APPROVED_PAYMENT_PENDING', 'REJECTED', 'VERIFIED'
        )),
    admin_notes           TEXT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    reviewed_at           TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_verification_requests_user ON verification_requests (user_id);
CREATE INDEX IF NOT EXISTS idx_verification_requests_vehicle ON verification_requests (vehicle_id);
CREATE INDEX IF NOT EXISTS idx_verification_requests_status ON verification_requests (status);

CREATE TABLE IF NOT EXISTS payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    vehicle_id          UUID REFERENCES vehicles(id) ON DELETE SET NULL,
    reference_id        UUID NOT NULL,
    payment_type        VARCHAR(20) NOT NULL
        CHECK (payment_type IN ('VERIFICATION', 'LISTING')),
    amount              NUMERIC(14, 2) NOT NULL,
    currency            VARCHAR(3) NOT NULL DEFAULT 'LKR',
    status              VARCHAR(20) NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'SUCCESS', 'FAILED', 'CANCELLED')),
    payhere_order_id    VARCHAR(255) NOT NULL UNIQUE,
    payhere_payment_id  VARCHAR(255) UNIQUE,
    raw_payload         JSONB,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at             TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_payments_reference ON payments (payment_type, reference_id);
CREATE INDEX IF NOT EXISTS idx_payments_user ON payments (user_id);
