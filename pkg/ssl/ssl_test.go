package ssl

import (
	"strings"
	"testing"
)

func TestCheckGoogle(t *testing.T) {
	info, err := Check("google.com", 443)
	if err != nil {
		t.Skipf("network test skipped: %v", err)
	}

	if info.Domain != "google.com" {
		t.Errorf("domain = %s, want google.com", info.Domain)
	}
	if info.ValidFrom == "" {
		t.Error("validFrom should not be empty")
	}
	if info.ValidTo == "" {
		t.Error("validTo should not be empty")
	}
	if info.Issuer == "" || info.Issuer == "Unknown" {
		t.Error("issuer should not be empty")
	}
	if !strings.Contains(info.ValidFrom, "T") {
		t.Error("validFrom should be ISO 8601 format")
	}
	if !strings.Contains(info.ValidTo, "T") {
		t.Error("validTo should be ISO 8601 format")
	}

	t.Logf("SSL Info: domain=%s issuer=%s valid=%v daysUntil=%d",
		info.Domain, info.Issuer, info.IsValid, info.DaysUntilExpiry)
}

func TestCheckSSLMonDev(t *testing.T) {
	info, err := Check("sslmon.dev", 443)
	if err != nil {
		t.Fatalf("Check(sslmon.dev) failed: %v", err)
	}
	if info.Domain != "sslmon.dev" {
		t.Errorf("domain = %s, want sslmon.dev", info.Domain)
	}
	if info.ValidFrom == "" {
		t.Error("validFrom should not be empty")
	}
	if info.ValidTo == "" {
		t.Error("validTo should not be empty")
	}
	if info.Issuer == "" || info.Issuer == "Unknown" {
		t.Error("issuer should not be empty")
	}
	t.Logf("sslmon.dev: issuer=%s subject=%s valid=%v daysUntil=%d",
		info.Issuer, info.Subject, info.IsValid, info.DaysUntilExpiry)
}

func TestCheckWwwBoRun(t *testing.T) {
	info, err := Check("www.bo.run", 443)
	if err != nil {
		t.Fatalf("Check(www.bo.run) failed: %v", err)
	}
	if info.Domain != "www.bo.run" {
		t.Errorf("domain = %s, want www.bo.run", info.Domain)
	}
	if info.ValidTo == "" {
		t.Error("validTo should not be empty")
	}
	t.Logf("www.bo.run: issuer=%s subject=%s valid=%v daysUntil=%d",
		info.Issuer, info.Subject, info.IsValid, info.DaysUntilExpiry)
}

func TestCheckInvalidDomain(t *testing.T) {
	_, err := Check("this-domain-does-not-exist-12345.com", 443)
	if err == nil {
		t.Error("expected error for invalid domain")
	}
}
