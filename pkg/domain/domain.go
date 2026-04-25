package domain

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Info struct {
	Domain           string `json:"domain"`
	RegistrationDate string `json:"registrationDate,omitempty"`
	ExpirationDate   string `json:"expirationDate,omitempty"`
	Registrar        string `json:"registrar,omitempty"`
	Registrant       string `json:"registrant,omitempty"`
	Status           string `json:"status,omitempty"`
	DaysUntilExpiry  int    `json:"daysUntilExpiry"`
}

func Lookup(domain string) (*Info, error) {
	info, err := queryRDAP(domain)
	if err == nil {
		return info, nil
	}
	return queryWhois(domain)
}

func queryRDAP(domain string) (*Info, error) {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid domain format")
	}
	tld := parts[len(parts)-1]

	rdapServer, err := getRDAPServer(tld)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%sdomain/%s", rdapServer, domain)
	resp, err := httpGet(url)
	if err != nil {
		return nil, err
	}

	var data rdapResponse
	if err := json.Unmarshal([]byte(resp), &data); err != nil {
		return nil, fmt.Errorf("failed to parse RDAP response: %w", err)
	}

	return parseRDAP(&data, domain), nil
}

type rdapResponse struct {
	Events   []rdapEvent   `json:"events"`
	Entities []rdapEntity  `json:"entities"`
	Status   []string      `json:"status"`
}

type rdapEvent struct {
	Action string `json:"eventAction"`
	Date   string `json:"eventDate"`
}

type rdapEntity struct {
	Roles      []string  `json:"roles"`
	VcardArray []any     `json:"vcardArray"`
}

type rdapBootstrap struct {
	Services [][2]any `json:"services"`
}

func getRDAPServer(tld string) (string, error) {
	resp, err := httpGet("https://data.iana.org/rdap/dns.json")
	if err != nil {
		return "", fmt.Errorf("failed to fetch RDAP bootstrap: %w", err)
	}

	var bootstrap rdapBootstrap
	if err := json.Unmarshal([]byte(resp), &bootstrap); err != nil {
		return "", fmt.Errorf("failed to parse RDAP bootstrap: %w", err)
	}

	for _, service := range bootstrap.Services {
		tlds, ok := service[0].([]any)
		if !ok {
			continue
		}
		for _, t := range tlds {
			if ts, ok := t.(string); ok && ts == tld {
				servers, ok := service[1].([]any)
				if !ok || len(servers) == 0 {
					continue
				}
				if s, ok := servers[0].(string); ok {
					if !strings.HasSuffix(s, "/") {
						s += "/"
					}
					return s, nil
				}
			}
		}
	}
	return "", fmt.Errorf("no RDAP server found for TLD: %s", tld)
}

func parseRDAP(data *rdapResponse, domain string) *Info {
	info := &Info{Domain: domain}

	for _, event := range data.Events {
		switch event.Action {
		case "registration":
			info.RegistrationDate = event.Date
		case "expiration":
			info.ExpirationDate = event.Date
		}
	}

	for _, entity := range data.Entities {
		var name string
		if len(entity.VcardArray) >= 2 {
			if fields, ok := entity.VcardArray[1].([]any); ok {
				for _, field := range fields {
					if f, ok := field.([]any); ok && len(f) >= 4 {
						if fn, ok := f[0].(string); ok && fn == "fn" {
							if n, ok := f[3].(string); ok {
								name = n
								break
							}
						}
					}
				}
			}
		}
		for _, role := range entity.Roles {
			if role == "registrar" && name != "" {
				info.Registrar = name
			}
			if role == "registrant" && name != "" {
				info.Registrant = name
			}
		}
	}

	if len(data.Status) > 0 {
		info.Status = strings.Join(data.Status, ", ")
	}

	if info.ExpirationDate != "" {
		if t, err := time.Parse(time.RFC3339, info.ExpirationDate); err == nil {
			info.DaysUntilExpiry = daysUntil(t)
		}
	}

	return info
}

func queryWhois(domain string) (*Info, error) {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid domain format")
	}
	tld := parts[len(parts)-1]

	whoisServer, err := getWhoisServer(tld)
	if err != nil {
		return nil, err
	}

	raw, err := whoisQuery(domain, whoisServer)
	if err != nil {
		return nil, err
	}

	return parseWhois(raw, domain), nil
}

func getWhoisServer(tld string) (string, error) {
	raw, err := whoisQuery(tld, "whois.iana.org")
	if err != nil {
		return "", fmt.Errorf("failed to query IANA for whois server: %w", err)
	}

	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		lower := strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(lower, "whois:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1]), nil
			}
		}
	}
	return "", fmt.Errorf("no whois server found for TLD: %s", tld)
}

func whoisQuery(query, server string) (string, error) {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(server, "43"), 10*time.Second)
	if err != nil {
		return "", fmt.Errorf("whois connection failed: %w", err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := fmt.Fprintf(conn, "%s\r\n", query); err != nil {
		return "", err
	}

	var buf strings.Builder
	b := make([]byte, 4096)
	for {
		n, err := conn.Read(b)
		if n > 0 {
			buf.Write(b[:n])
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return "", err
		}
	}

	return buf.String(), nil
}

var datePattern = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}|\d{4}-\d{2}-\d{2}|\d{2}/\d{2}/\d{4}|\d{2}-\w{3}-\d{4}|\d{4}-\d{2}-\d{2}T[\d:]+Z?)`)

func parseWhois(data, domain string) *Info {
	info := &Info{Domain: domain}
	lines := strings.Split(data, "\n")

	for _, line := range lines {
		lower := strings.ToLower(strings.TrimSpace(line))

		if isRegDate(lower) && info.RegistrationDate == "" {
			if m := datePattern.FindString(line); m != "" {
				info.RegistrationDate = normalizeDate(m)
			}
		}
		if isExpDate(lower) && info.ExpirationDate == "" {
			if m := datePattern.FindString(line); m != "" {
				info.ExpirationDate = normalizeDate(m)
			}
		}
		if isRegistrar(lower) && info.Registrar == "" {
			if parts := strings.SplitN(line, ":", 2); len(parts) == 2 {
				info.Registrar = strings.TrimSpace(parts[1])
			}
		}
		if isRegistrant(lower) && info.Registrant == "" {
			if parts := strings.SplitN(line, ":", 2); len(parts) == 2 {
				info.Registrant = strings.TrimSpace(parts[1])
			}
		}
		if strings.HasPrefix(lower, "status:") && info.Status == "" {
			if parts := strings.SplitN(line, ":", 2); len(parts) == 2 {
				info.Status = strings.TrimSpace(parts[1])
			}
		}
	}

	if info.ExpirationDate != "" {
		if t, err := time.Parse(time.RFC3339, info.ExpirationDate); err == nil {
			info.DaysUntilExpiry = daysUntil(t)
		}
	}

	return info
}

func isRegDate(lower string) bool {
	return strings.Contains(lower, "creation date") ||
		strings.Contains(lower, "created") ||
		strings.Contains(lower, "registered") ||
		strings.Contains(lower, "registration time")
}

func isExpDate(lower string) bool {
	return strings.Contains(lower, "expiry date") ||
		strings.Contains(lower, "expiration") ||
		strings.Contains(lower, "expires") ||
		strings.Contains(lower, "expiration time")
}

func isRegistrar(lower string) bool {
	return lower == "registrar:" ||
		strings.HasPrefix(lower, "registrar:") ||
		strings.HasPrefix(lower, "sponsoring registrar:")
}

func isRegistrant(lower string) bool {
	return strings.HasPrefix(lower, "registrant:") ||
		strings.HasPrefix(lower, "registrant name:") ||
		strings.HasPrefix(lower, "registrant organization:") ||
		strings.HasPrefix(lower, "registrant contact:")
}

func normalizeDate(s string) string {
	s = strings.TrimSpace(s)

	if strings.Contains(s, "T") {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}

	if matched, _ := regexp.MatchString(`^\d{4}-\d{2}-\d{2}$`, s); matched {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}

	if matched, _ := regexp.MatchString(`^\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}$`, s); matched {
		if t, err := time.Parse("2006-01-02 15:04:05", s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}

	if strings.Contains(s, "/") {
		parts := strings.Split(s, "/")
		if len(parts) == 3 {
			for _, layout := range []string{"01/02/2006", "02/01/2006"} {
				if t, err := time.Parse(layout, s); err == nil {
					return t.UTC().Format(time.RFC3339)
				}
			}
		}
	}

	if matched, _ := regexp.MatchString(`\d{2}-\w{3}-\d{4}`, s); matched {
		if t, err := time.Parse("02-Jan-2006", s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}

	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC().Format(time.RFC3339)
	}

	return s
}

func daysUntil(t time.Time) int {
	return int(time.Until(t).Hours() / 24)
}

func httpGet(url string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "sslmon-cli/1.0.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
