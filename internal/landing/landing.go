// Package landing backs the public club landing page: requests for one message
// (SMS or email) when sign-ups open, and anonymous funnel counters.
package landing

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/nyaruka/phonenumbers"
)

// DefaultRegion is used to interpret numbers typed without a country prefix.
const DefaultRegion = "MD"

// OpeningCampaign names the single pre-opening notification campaign.
const OpeningCampaign = "opening"

// ErrInvalidPhone is returned when a phone number cannot be normalized.
var ErrInvalidPhone = errors.New("invalid phone number")

// ErrInvalidEmail is returned when an email address is not usable.
var ErrInvalidEmail = errors.New("invalid email address")

// ErrInvalidContact is returned unless exactly one of phone and email is given.
var ErrInvalidContact = errors.New("exactly one of phone and email is required")

// maxSourceLen bounds the acquisition source label.
const maxSourceLen = 64

// Store persists landing page data.
type Store interface {
	// SaveOpeningAlert stores the request. It succeeds without change when the
	// same phone number or email was already registered for the campaign.
	SaveOpeningAlert(ctx context.Context, a OpeningAlert) error
	// CountEvent increments today's counter for an anonymous event.
	CountEvent(ctx context.Context, e Event) error
}

// OpeningAlert is a request for one message when sign-ups open. Exactly one of
// PhoneE164 and Email is set.
type OpeningAlert struct {
	ClubSlug  string
	Campaign  string
	PhoneE164 string
	Email     string
	Locale    string
	Source    string
}

// Event is an anonymous landing page event. It carries no identifiers.
type Event struct {
	ClubSlug string
	Name     string
	Locale   string
	Release  string
	Source   string
}

// Service implements the landing page use cases for one club.
type Service struct {
	store    Store
	clubSlug string
}

// NewService builds the service for the club identified by slug.
func NewService(store Store, clubSlug string) *Service {
	return &Service{store: store, clubSlug: clubSlug}
}

// Contact is how a visitor asked to be told: a phone number or an email
// address, as typed. Exactly one must be filled in.
type Contact struct {
	Phone string
	Email string
}

// RegisterOpeningAlert validates and normalizes the contact and stores the
// request. Registering the same contact twice is not an error.
func (s *Service) RegisterOpeningAlert(ctx context.Context, c Contact, locale, source string) error {
	alert := OpeningAlert{
		ClubSlug: s.clubSlug,
		Campaign: OpeningCampaign,
		Locale:   locale,
		Source:   CleanSource(source),
	}
	hasPhone, hasEmail := strings.TrimSpace(c.Phone) != "", strings.TrimSpace(c.Email) != ""
	var err error
	switch {
	case hasPhone == hasEmail:
		return ErrInvalidContact
	case hasPhone:
		alert.PhoneE164, err = NormalizePhone(c.Phone)
	default:
		alert.Email, err = NormalizeEmail(c.Email)
	}
	if err != nil {
		return err
	}
	return s.store.SaveOpeningAlert(ctx, alert)
}

// RecordEvent counts an anonymous event.
func (s *Service) RecordEvent(ctx context.Context, name, locale, release, source string) error {
	return s.store.CountEvent(ctx, Event{
		ClubSlug: s.clubSlug,
		Name:     name,
		Locale:   locale,
		Release:  release,
		Source:   CleanSource(source),
	})
}

// NormalizePhone converts a typed phone number to E.164. Spaces, punctuation
// and international formats are accepted; numbers without a country prefix are
// read as Moldovan.
func NormalizePhone(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 32 {
		return "", ErrInvalidPhone
	}
	// "00" is the international call prefix in Moldova and most of Europe.
	if strings.HasPrefix(raw, "00") {
		raw = "+" + raw[2:]
	}
	num, err := phonenumbers.Parse(raw, DefaultRegion)
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", ErrInvalidPhone
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}

// NormalizeEmail checks that raw is a single, plain, deliverable-looking email
// address and returns it lower-cased. It checks the syntax and the shape of the
// domain; it does not look the domain up, so a well-formed address at a domain
// that does not exist still passes.
func NormalizeEmail(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	// 254 is the longest address SMTP can carry (RFC 5321).
	if raw == "" || len(raw) > 254 {
		return "", ErrInvalidEmail
	}
	for _, r := range raw {
		if r <= ' ' || r == 0x7f {
			return "", ErrInvalidEmail
		}
	}
	addr, err := mail.ParseAddress(raw)
	// Equality rejects display names, comments and quoted forms such as
	// "Ion <ion@example.com>", which ParseAddress would otherwise accept.
	if err != nil || addr.Address != raw {
		return "", ErrInvalidEmail
	}
	at := strings.LastIndexByte(raw, '@')
	local, domain := raw[:at], strings.ToLower(raw[at+1:])
	if len(local) > 64 || strings.ContainsAny(local, `"()<>,;:\[]`) || !validDomain(domain) {
		return "", ErrInvalidEmail
	}
	return strings.ToLower(local) + "@" + domain, nil
}

// validDomain reports whether domain is a dotted host name with a plausible
// top-level domain. Bare hosts ("localhost") and IP literals are refused.
func validDomain(domain string) bool {
	labels := strings.Split(domain, ".")
	if len(labels) < 2 || len(domain) > 253 {
		return false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
				return false
			}
		}
	}
	tld := labels[len(labels)-1]
	if len(tld) < 2 {
		return false
	}
	// A TLD is letters, or a punycode label (xn--...).
	if strings.HasPrefix(tld, "xn--") {
		return true
	}
	for _, r := range tld {
		if r < 'a' || r > 'z' {
			return false
		}
	}
	return true
}

// CleanSource reduces an acquisition source to a short, safe label so free
// text typed into a URL cannot end up stored as-is.
func CleanSource(source string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(source)) {
		if b.Len() >= maxSourceLen {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
