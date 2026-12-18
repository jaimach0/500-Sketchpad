package httpclient

import (
	"net/http"
	"testing"
)

func TestSECFilingURL(t *testing.T) {
	const path = "/Archives/edgar/data/123/000012345678901234/form4-1.xml"
	for _, host := range []string{"www.sec.gov", "SEC.GOV", "www.sec.gov:443"} {
		got, err := secFilingURL("https://" + host + path)
		if err != nil || got != "https://www.sec.gov"+path {
			t.Fatalf("canonical SEC filing: %q, %v", got, err)
		}
	}
	for _, raw := range []string{
		"https://filings.example" + path, "http://www.sec.gov" + path,
		"https://www.sec.gov:8443" + path, "https://user@www.sec.gov" + path,
		"https://www.sec.gov/other/form4.xml", path, "https://www.sec.gov" + path + "?preview=true",
	} {
		if _, err := secFilingURL(raw); err == nil {
			t.Errorf("accepted noncanonical source %q", raw)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetSECFilingDoesNotFollowRedirect(t *testing.T) {
	const path = "/Archives/edgar/data/123/000012345678901234/form4-1.xml"
	client := *filingClient
	original := filingClient
	t.Cleanup(func() { filingClient = original })
	filingClient = &client
	calls := 0
	client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls != 1 || r.URL.String() != "https://www.sec.gov"+path || r.UserAgent() != "filing-reader" {
			t.Fatalf("unexpected outgoing filing request: %s", r.URL)
		}
		return &http.Response{StatusCode: http.StatusFound, Header: http.Header{
			"Location": {"https://filings.example" + path},
		}, Body: http.NoBody, Request: r}, nil
	})
	resp, err := GetSECFiling("https://sec.gov"+path, "filing-reader")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound || calls != 1 {
		t.Fatalf("unexpected status %d or number of requests %d", resp.StatusCode, calls)
	}
}
