package landing

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is the Store backed by PostgreSQL.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore builds the store.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// SaveOpeningAlert inserts the request; an existing one is left untouched.
func (s *PostgresStore) SaveOpeningAlert(ctx context.Context, a OpeningAlert) error {
	// One statement per contact kind: each has its own unique index.
	query, contact := `
		INSERT INTO opening_alerts (club_id, campaign, phone_e164, locale, source)
		SELECT id, $2, $3, $4, NULLIF($5, '') FROM clubs WHERE slug = $1
		ON CONFLICT (club_id, campaign, phone_e164) DO NOTHING`, a.PhoneE164
	if a.Email != "" {
		query, contact = `
		INSERT INTO opening_alerts (club_id, campaign, email, locale, source)
		SELECT id, $2, $3, $4, NULLIF($5, '') FROM clubs WHERE slug = $1
		ON CONFLICT (club_id, campaign, email) WHERE email IS NOT NULL DO NOTHING`, a.Email
	}
	tag, err := s.pool.Exec(ctx, query, a.ClubSlug, a.Campaign, contact, a.Locale, a.Source)
	if err != nil {
		return fmt.Errorf("save opening alert: %w", err)
	}
	if tag.RowsAffected() == 0 {
		// Either a duplicate (fine) or an unknown club (a configuration error
		// that must not be reported to the visitor as success).
		return s.requireClub(ctx, a.ClubSlug)
	}
	return nil
}

// CountEvent increments today's counter for the event.
func (s *PostgresStore) CountEvent(ctx context.Context, e Event) error {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO landing_event_counts (club_id, day, event, locale, release, source, count)
		SELECT id, (now() AT TIME ZONE 'Europe/Chisinau')::date, $2, $3, $4, $5, 1
		FROM clubs WHERE slug = $1
		ON CONFLICT (club_id, day, event, locale, release, source)
		DO UPDATE SET count = landing_event_counts.count + 1`,
		e.ClubSlug, e.Name, e.Locale, e.Release, e.Source)
	if err != nil {
		return fmt.Errorf("count landing event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return s.requireClub(ctx, e.ClubSlug)
	}
	return nil
}

func (s *PostgresStore) requireClub(ctx context.Context, slug string) error {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM clubs WHERE slug = $1)`, slug).Scan(&exists); err != nil {
		return fmt.Errorf("look up club: %w", err)
	}
	if !exists {
		return fmt.Errorf("club %q does not exist", slug)
	}
	return nil
}
