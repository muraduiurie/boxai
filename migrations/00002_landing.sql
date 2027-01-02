-- +goose Up
ALTER TABLE clubs ADD COLUMN slug text;
UPDATE clubs SET slug = id::text WHERE slug IS NULL;
ALTER TABLE clubs ALTER COLUMN slug SET NOT NULL;
ALTER TABLE clubs ADD CONSTRAINT clubs_slug_key UNIQUE (slug);

-- The club this deployment serves. Configuration, not member data.
INSERT INTO clubs (slug, name) VALUES ('legio', 'LEGIO') ON CONFLICT (slug) DO NOTHING;

-- Requests for one SMS when sign-ups open. Holds a phone number and nothing
-- else that identifies a person: no name, no account, no marketing opt-in.
CREATE TABLE opening_alerts (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    club_id     uuid NOT NULL REFERENCES clubs (id),
    campaign    text NOT NULL,
    phone_e164  text NOT NULL,
    locale      text NOT NULL,
    source      text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    -- Set when the single SMS has been sent; drives the deletion policy.
    notified_at timestamptz,
    UNIQUE (club_id, campaign, phone_e164)
);

-- Anonymous daily counters for the landing page funnel. No identifiers.
CREATE TABLE landing_event_counts (
    club_id uuid NOT NULL REFERENCES clubs (id),
    day     date NOT NULL,
    event   text NOT NULL,
    locale  text NOT NULL,
    release text NOT NULL,
    source  text NOT NULL DEFAULT '',
    count   bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (club_id, day, event, locale, release, source)
);

-- +goose Down
DROP TABLE landing_event_counts;
DROP TABLE opening_alerts;
DELETE FROM clubs WHERE slug = 'legio';
ALTER TABLE clubs DROP COLUMN slug;
