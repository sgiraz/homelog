package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchRatesFallsBackToSecondSource(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer down.Close()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"amount":1,"base":%q,"rates":{%q:0.0058}}`, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	}))
	defer up.Close()

	saved := exchangeRateURLs
	t.Cleanup(func() { exchangeRateURLs = saved })

	exchangeRateURLs = []string{down.URL, up.URL}
	got, failure := fetchRates(http.DefaultClient, "JPY", "EUR")
	if failure != nil {
		t.Fatalf("unexpected failure: %+v", failure)
	}
	if got.Rates["EUR"] != 0.0058 {
		t.Fatalf("rate = %v, want 0.0058", got.Rates["EUR"])
	}

	exchangeRateURLs = []string{down.URL, down.URL}
	if _, failure := fetchRates(http.DefaultClient, "JPY", "EUR"); failure == nil || failure.code != "exchange_rate_unavailable" {
		t.Fatalf("failure = %+v, want exchange_rate_unavailable", failure)
	}
}
