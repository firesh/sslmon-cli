package domain

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestParseRDAP(t *testing.T) {
	raw := `{
		"events": [
			{"eventAction": "registration", "eventDate": "2020-01-01T00:00:00Z"},
			{"eventAction": "expiration", "eventDate": "2025-01-01T00:00:00Z"}
		],
		"entities": [
			{
				"roles": ["registrar"],
				"vcardArray": ["vcard", [["fn", {}, "text", "Example Registrar Inc."]]]
			},
			{
				"roles": ["registrant"],
				"vcardArray": ["vcard", [["fn", {}, "text", "John Doe"]]]
			}
		],
		"status": ["client transfer prohibited", "server delete prohibited"]
	}`

	var data rdapResponse
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		t.Fatal(err)
	}

	result := parseRDAP(&data, "example.com")
	if result.Domain != "example.com" {
		t.Errorf("domain = %s, want example.com", result.Domain)
	}
	if result.RegistrationDate != "2020-01-01T00:00:00Z" {
		t.Errorf("registrationDate = %s, want 2020-01-01T00:00:00Z", result.RegistrationDate)
	}
	if result.ExpirationDate != "2025-01-01T00:00:00Z" {
		t.Errorf("expirationDate = %s, want 2025-01-01T00:00:00Z", result.ExpirationDate)
	}
	if result.Registrar != "Example Registrar Inc." {
		t.Errorf("registrar = %s, want Example Registrar Inc.", result.Registrar)
	}
	if result.Registrant != "John Doe" {
		t.Errorf("registrant = %s, want John Doe", result.Registrant)
	}
	if !strings.Contains(result.Status, "client transfer prohibited") {
		t.Errorf("status = %s, want to contain 'client transfer prohibited'", result.Status)
	}
}

func TestParseWhois(t *testing.T) {
	raw := `
Domain Name: EXAMPLE.COM
Creation Date: 2020-01-01T00:00:00Z
Registry Expiry Date: 2025-01-01T00:00:00Z
Registrar: Example Registrar Inc.
Registrant Name: John Doe
Status: clientTransferProhibited
`

	result := parseWhois(raw, "example.com")
	if result.Domain != "example.com" {
		t.Errorf("domain = %s, want example.com", result.Domain)
	}
	if !strings.Contains(result.RegistrationDate, "2020-01-01") {
		t.Errorf("registrationDate = %s, want to contain 2020-01-01", result.RegistrationDate)
	}
	if !strings.Contains(result.ExpirationDate, "2025-01-01") {
		t.Errorf("expirationDate = %s, want to contain 2025-01-01", result.ExpirationDate)
	}
	if result.Registrar != "Example Registrar Inc." {
		t.Errorf("registrar = %s, want Example Registrar Inc.", result.Registrar)
	}
	if result.Registrant != "John Doe" {
		t.Errorf("registrant = %s, want John Doe", result.Registrant)
	}
	if result.Status != "clientTransferProhibited" {
		t.Errorf("status = %s, want clientTransferProhibited", result.Status)
	}
}

func TestNormalizeDate(t *testing.T) {
	tests := []struct {
		input    string
		contains string
	}{
		{"2020-01-01", "2020-01-01T00:00:00Z"},
		{"2020-01-01T00:00:00Z", "2020-01-01T00:00:00Z"},
		{"2018-05-18 23:33:35", "2018-05-18T23:33:35Z"},
		{"15-Sep-1997", "1997-09-15"},
		{"09/15/1997", "1997-09-15"},
	}

	for _, tt := range tests {
		result := normalizeDate(tt.input)
		if !strings.Contains(result, tt.contains) {
			t.Errorf("normalizeDate(%s) = %s, want to contain %s", tt.input, result, tt.contains)
		}
	}

	if result := normalizeDate("not-a-date"); result != "not-a-date" {
		t.Errorf("normalizeDate(invalid) = %s, want not-a-date", result)
	}
}

func TestDomainLookupSSLMon(t *testing.T) {
	result, err := Lookup("sslmon.dev")
	if err != nil {
		t.Fatalf("Lookup(sslmon.dev) failed: %v", err)
	}
	if result.Domain != "sslmon.dev" {
		t.Errorf("domain = %s, want sslmon.dev", result.Domain)
	}
	if result.RegistrationDate == "" {
		t.Error("registrationDate should not be empty")
	}
	if result.ExpirationDate == "" {
		t.Error("expirationDate should not be empty")
	}
	if !strings.Contains(result.ExpirationDate, "T") {
		t.Error("expirationDate should be ISO 8601 format")
	}
	t.Logf("sslmon.dev: registrar=%s status=%s regDate=%s expDate=%s daysUntil=%d",
		result.Registrar, result.Status, result.RegistrationDate, result.ExpirationDate, result.DaysUntilExpiry)
}

func TestDomainLookupBoRun(t *testing.T) {
	result, err := Lookup("bo.run")
	if err != nil {
		t.Fatalf("Lookup(bo.run) failed: %v", err)
	}
	if result.Domain != "bo.run" {
		t.Errorf("domain = %s, want bo.run", result.Domain)
	}
	if result.ExpirationDate == "" {
		t.Error("expirationDate should not be empty")
	}
	t.Logf("bo.run: registrar=%s status=%s regDate=%s expDate=%s daysUntil=%d",
		result.Registrar, result.Status, result.RegistrationDate, result.ExpirationDate, result.DaysUntilExpiry)
}

func TestDaysUntil(t *testing.T) {
	result := daysUntil(time.Now().AddDate(0, 0, -30))
	if result < -31 || result > -29 {
		t.Errorf("daysUntil(30 days ago) = %d, want around -30", result)
	}

	result = daysUntil(time.Now().AddDate(0, 0, 30))
	if result < 29 || result > 31 {
		t.Errorf("daysUntil(30 days from now) = %d, want around 30", result)
	}
}
