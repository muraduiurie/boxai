-- +goose Up
-- A request now holds either a phone number (one SMS) or an email address
-- (one email), never both and never neither.
ALTER TABLE opening_alerts ALTER COLUMN phone_e164 DROP NOT NULL;
ALTER TABLE opening_alerts ADD COLUMN email text;
ALTER TABLE opening_alerts
    ADD CONSTRAINT opening_alerts_one_contact CHECK (num_nonnulls(phone_e164, email) = 1);
-- Addresses are stored lower-cased, so this also deduplicates by case.
CREATE UNIQUE INDEX opening_alerts_email_key
    ON opening_alerts (club_id, campaign, email) WHERE email IS NOT NULL;

-- +goose Down
DROP INDEX opening_alerts_email_key;
ALTER TABLE opening_alerts DROP CONSTRAINT opening_alerts_one_contact;
DELETE FROM opening_alerts WHERE phone_e164 IS NULL;
ALTER TABLE opening_alerts DROP COLUMN email;
ALTER TABLE opening_alerts ALTER COLUMN phone_e164 SET NOT NULL;
