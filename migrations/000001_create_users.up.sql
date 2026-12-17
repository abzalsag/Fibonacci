CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

                       email VARCHAR(255) NOT NULL,
                       password_hash TEXT NOT NULL,

                       full_name VARCHAR(150) NOT NULL,
                       phone VARCHAR(30),

                       status VARCHAR(20) NOT NULL DEFAULT 'active'
                           CHECK (status IN ('active', 'suspended', 'pending')),

                       email_verified_at TIMESTAMPTZ,

                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                       updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                       CONSTRAINT users_email_not_empty CHECK (length(trim(email)) > 0),
                       CONSTRAINT users_full_name_not_empty CHECK (length(trim(full_name)) > 0)
);

CREATE UNIQUE INDEX users_email_unique_idx
    ON users (LOWER(email));

CREATE INDEX users_status_idx
    ON users (status);