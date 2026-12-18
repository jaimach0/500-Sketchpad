package httpclient

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var filingPath = regexp.MustCompile(`^/Archives/edgar/data/[0-9]+/[0-9]+/[A-Za-z0-9_.-]+[.]xml$`)

func secFilingURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") ||
		!(strings.EqualFold(u.Hostname(), "www.sec.gov") || strings.EqualFold(u.Hostname(), "sec.gov")) ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawPath != "" || !filingPath.MatchString(u.Path) {
		return "", errors.New("invalid SEC filing URL")
	}
	// Only the checked document path comes from the provider, never the origin.
	return "https://www.sec.gov" + u.Path, nil
}

var filingClient = &http.Client{
	Timeout:       Default.Timeout,
	Transport:     Default.Transport,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// GetSECFiling requests a direct SEC archive document and never follows redirects.
func GetSECFiling(raw, userAgent string) (*http.Response, error) {
	target, err := secFilingURL(raw)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	return filingClient.Do(req)
}
