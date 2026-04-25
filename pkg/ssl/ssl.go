package ssl

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

type Info struct {
	Domain          string `json:"domain"`
	ValidFrom       string `json:"validFrom"`
	ValidTo         string `json:"validTo"`
	Issuer          string `json:"issuer"`
	Subject         string `json:"subject"`
	IsValid         bool   `json:"isValid"`
	DaysUntilExpiry int    `json:"daysUntilExpiry"`
}

func Check(domain string, port int) (*Info, error) {
	addr := net.JoinHostPort(domain, fmt.Sprintf("%d", port))
	conn, err := tls.DialWithDialer(
		&net.Dialer{Timeout: 10 * time.Second},
		"tcp",
		addr,
		&tls.Config{ServerName: domain},
	)
	if err != nil {
		return nil, fmt.Errorf("TLS connection failed: %w", err)
	}
	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil, fmt.Errorf("no SSL certificate found for %s:%d", domain, port)
	}

	cert := certs[0]
	now := time.Now()
	isValid := now.After(cert.NotBefore) && now.Before(cert.NotAfter)
	daysUntil := int(time.Until(cert.NotAfter).Hours() / 24)

	issuer := "Unknown"
	if cert.Issuer.CommonName != "" {
		issuer = cert.Issuer.CommonName
	}

	subject := domain
	if cert.Subject.CommonName != "" {
		subject = cert.Subject.CommonName
	}

	return &Info{
		Domain:          domain,
		ValidFrom:       cert.NotBefore.UTC().Format(time.RFC3339),
		ValidTo:         cert.NotAfter.UTC().Format(time.RFC3339),
		Issuer:          issuer,
		Subject:         subject,
		IsValid:         isValid,
		DaysUntilExpiry: daysUntil,
	}, nil
}
