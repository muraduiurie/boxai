package landing

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestNormalizePhone(t *testing.T) {
	valid := map[string]string{
		"+373 69 123 456":  "+37369123456",
		"069 123 456":      "+37369123456",
		"069123456":        "+37369123456",
		"(069) 123-456":    "+37369123456",
		"00373 69 123 456": "+37369123456",
		"  +37369123456  ": "+37369123456",
		"+40 721 234 567":  "+40721234567",
		"+44 20 7946 0958": "+442079460958",
		"+7 912 345-67-89": "+79123456789",
	}
	for in, want := range valid {
		got, err := NormalizePhone(in)
		if err != nil {
			t.Errorf("NormalizePhone(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizePhone(%q) = %q, want %q", in, got, want)
		}
	}

	invalid := []string{"", "   ", "123", "abc", "+373 1", "069 123 45", "+999 123 456 789",
		"0691234560691234560691234560691234"}
	for _, in := range invalid {
		if got, err := NormalizePhone(in); !errors.Is(err, ErrInvalidPhone) {
			t.Errorf("NormalizePhone(%q) = %q, %v; want ErrInvalidPhone", in, got, err)
		}
	}
}

func TestCleanSource(t *testing.T) {
	cases := map[string]string{
		"":                      "",
		"Instagram":             "instagram",
		" fb_ads-2027.01 ":      "fb_ads-2027.01",
		"<script>alert(1)":      "scriptalert1",
		"ion popescu 069123456": "ionpopescu069123456",
	}
	for in, want := range cases {
		if got := CleanSource(in); got != want {
			t.Errorf("CleanSource(%q) = %q, want %q", in, got, want)
		}
	}
	long := make([]byte, 200)
	for i := range long {
		long[i] = 'a'
	}
	if got := CleanSource(string(long)); len(got) != maxSourceLen {
		t.Errorf("CleanSource length = %d, want %d", len(got), maxSourceLen)
	}
}

type memStore struct {
	alerts []OpeningAlert
	events []Event
}

func (m *memStore) SaveOpeningAlert(_ context.Context, a OpeningAlert) error {
	for _, e := range m.alerts {
		if e.ClubSlug == a.ClubSlug && e.Campaign == a.Campaign && e.PhoneE164 == a.PhoneE164 && e.Email == a.Email {
			return nil
		}
	}
	m.alerts = append(m.alerts, a)
	return nil
}

func (m *memStore) CountEvent(_ context.Context, e Event) error {
	m.events = append(m.events, e)
	return nil
}

func TestRegisterOpeningAlertDeduplicatesByNormalizedNumber(t *testing.T) {
	store := &memStore{}
	svc := NewService(store, "legio")
	for _, raw := range []string{"069 123 456", "+373 69 123 456", "0037369123456"} {
		if err := svc.RegisterOpeningAlert(context.Background(), Contact{Phone: raw}, "ro", "Instagram"); err != nil {
			t.Fatalf("RegisterOpeningAlert(%q): %v", raw, err)
		}
	}
	if len(store.alerts) != 1 {
		t.Fatalf("stored %d alerts, want 1", len(store.alerts))
	}
	got := store.alerts[0]
	want := OpeningAlert{ClubSlug: "legio", Campaign: OpeningCampaign, PhoneE164: "+37369123456", Locale: "ro", Source: "instagram"}
	if got != want {
		t.Errorf("stored %+v, want %+v", got, want)
	}
}

func TestRegisterOpeningAlertRejectsInvalidWithoutStoring(t *testing.T) {
	store := &memStore{}
	svc := NewService(store, "legio")
	if err := svc.RegisterOpeningAlert(context.Background(), Contact{Phone: "12"}, "ro", ""); !errors.Is(err, ErrInvalidPhone) {
		t.Fatalf("err = %v, want ErrInvalidPhone", err)
	}
	if len(store.alerts) != 0 {
		t.Fatalf("stored %d alerts, want 0", len(store.alerts))
	}
}

func TestNormalizeEmail(t *testing.T) {
	valid := map[string]string{
		"ion@example.md":              "ion@example.md",
		"  Ion.Popescu@Example.MD  ":  "ion.popescu@example.md",
		"ion+legio@mail.example.com":  "ion+legio@mail.example.com",
		"i_o-n@sub-domain.example.co": "i_o-n@sub-domain.example.co",
		"ion@xn--e1afmkfd.xn--p1ai":   "ion@xn--e1afmkfd.xn--p1ai",
	}
	for in, want := range valid {
		got, err := NormalizeEmail(in)
		if err != nil {
			t.Errorf("NormalizeEmail(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizeEmail(%q) = %q, want %q", in, got, want)
		}
	}

	invalid := []string{
		"", "   ", "ion", "ion@", "@example.md", "ion@example", "ion@localhost",
		"ion@.md", "ion@example..md", "ion@-example.md", "ion@example-.md",
		"ion@example.m", "ion@example.123", "ion@[127.0.0.1]", "ion@exa mple.md",
		"ion popescu@example.md", "ion@@example.md", "ion@example.md, ana@example.md",
		"Ion <ion@example.md>", "ion.@example.md", ".ion@example.md", "i..on@example.md",
		"ion@exam_ple.md", "ion@example.md\nBcc: x@example.md",
		strings.Repeat("a", 65) + "@example.md",
		"ion@" + strings.Repeat("a", 250) + ".md",
	}
	for _, in := range invalid {
		if got, err := NormalizeEmail(in); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("NormalizeEmail(%q) = %q, %v; want ErrInvalidEmail", in, got, err)
		}
	}
}

func TestRegisterOpeningAlertWithEmail(t *testing.T) {
	store := &memStore{}
	svc := NewService(store, "legio")
	for _, raw := range []string{"Ion@Example.md", " ion@example.md "} {
		if err := svc.RegisterOpeningAlert(context.Background(), Contact{Email: raw}, "ru", ""); err != nil {
			t.Fatalf("RegisterOpeningAlert(%q): %v", raw, err)
		}
	}
	if len(store.alerts) != 1 {
		t.Fatalf("stored %d alerts, want 1", len(store.alerts))
	}
	want := OpeningAlert{ClubSlug: "legio", Campaign: OpeningCampaign, Email: "ion@example.md", Locale: "ru"}
	if store.alerts[0] != want {
		t.Errorf("stored %+v, want %+v", store.alerts[0], want)
	}
}

func TestRegisterOpeningAlertNeedsExactlyOneContact(t *testing.T) {
	store := &memStore{}
	svc := NewService(store, "legio")
	for _, c := range []Contact{{}, {Phone: "069 123 456", Email: "ion@example.md"}, {Phone: "  ", Email: " "}} {
		if err := svc.RegisterOpeningAlert(context.Background(), c, "ro", ""); !errors.Is(err, ErrInvalidContact) {
			t.Errorf("contact %+v: err = %v, want ErrInvalidContact", c, err)
		}
	}
	if err := svc.RegisterOpeningAlert(context.Background(), Contact{Email: "ion@example"}, "ro", ""); !errors.Is(err, ErrInvalidEmail) {
		t.Errorf("err = %v, want ErrInvalidEmail", err)
	}
	if len(store.alerts) != 0 {
		t.Fatalf("stored %d alerts, want 0", len(store.alerts))
	}
}
