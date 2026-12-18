package aiclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSidecarEndpointFromConfig(t *testing.T) {
	for _, invalid := range []string{"", "/sidecar", "file:///sidecar", "https://service.example?q=1", "http://user@service.example"} {
		if c := New(invalid); c.endpoint != "" {
			t.Errorf("accepted unsupported sidecar address %q", invalid)
		}
	}
	if got := New("https://service.example/prefix/").endpoint; got != "https://service.example/prefix/explain-anomaly" {
		t.Errorf("unexpected endpoint: %q", got)
	}
}

func TestExplainConfiguredSidecar(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input ExplainRequest
		if r.URL.Path != "/prefix/explain-anomaly" || r.Method != http.MethodPost ||
			json.NewDecoder(r.Body).Decode(&input) != nil || input.Ticker != "DEMO" {
			t.Error("unexpected sidecar request")
		}
		json.NewEncoder(w).Encode(ExplainResponse{Summary: "sample"})
	}))
	defer server.Close()
	got, err := New(server.URL + "/prefix").Explain(&ExplainRequest{Ticker: "DEMO"})
	if err != nil || got.Summary != "sample" {
		t.Fatalf("unexpected explanation: %v, %v", got, err)
	}
}

func TestExplainOnlyCallsConfiguredEndpoint(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/explain-anomaly", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/moved", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("/moved", func(http.ResponseWriter, *http.Request) {
		t.Error("payload was forwarded")
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	if _, err := New(server.URL).Explain(&ExplainRequest{Ticker: "TEST"}); err == nil {
		t.Error("expected a sidecar response error for a redirect")
	}
}
