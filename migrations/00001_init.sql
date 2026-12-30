-- +goose Up
-- Baseline migration. Every top-level table carries club_id so multi-club
-- tenancy is not a rewrite later.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE clubs (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE clubs;
