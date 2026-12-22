-- +goose Up
CREATE TYPE DISABLED_BY as ENUM('owner', 'system', 'admin');

CREATE TABLE links (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code                 VARCHAR(12) NOT NULL UNIQUE,
    management_hash      BYTEA NOT NULL UNIQUE,
    url                  TEXT NOT NULL,
    deleted_at           TIMESTAMPTZ,
    disabled_at          TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    modified_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_accessed_at     TIMESTAMPTZ,
    disabled_by          DISABLED_BY
);

-- +goose Down
DROP TABLE links;
DROP TYPE DISABLED_BY;
