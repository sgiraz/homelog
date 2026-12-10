package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestExchangeRateURLs(t *testing.T) {
	frankfurterOnly := []string{defaultExchangeRateURL}
	for env, want := range map[string][]string{
		"":    frankfurterOnly,
		" , ": frankfurterOnly,
		"https://a.example/latest, https://b.example/latest": {"https://a.example/latest", "https://b.example/latest"},
	} {
		t.Setenv("EXCHANGE_RATE_URLS", env)
		if got := exchangeRateURLs(); !reflect.DeepEqual(got, want) {
			t.Errorf("EXCHANGE_RATE_URLS=%q: got %v, want %v", env, got, want)
		}
	}
}

func TestFetchRatesTriesSourcesInOrder(t *testing.T) {
	serve := func(h http.HandlerFunc) string {
		s := httptest.NewServer(h)
		t.Cleanup(s.Close)
		return s.URL
	}
	down := serve(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) })
	garbage := serve(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "<html>") })
	up := serve(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"amount":1,"base":%q,"rates":{%q:0.0058}}`, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	})

	got, err := fetchRates(http.DefaultClient, []string{down, garbage, up}, "JPY", "EUR")
	if err != nil || got.Rates["EUR"] != 0.0058 {
		t.Fatalf("got %+v, %v, want rate 0.0058", got, err)
	}

	if _, err := fetchRates(http.DefaultClient, []string{down}, "JPY", "EUR"); err == nil || errors.Is(err, errUnusableRateResponse) {
		t.Fatalf("source down: err = %v", err)
	}
	if _, err := fetchRates(http.DefaultClient, []string{garbage}, "JPY", "EUR"); !errors.Is(err, errUnusableRateResponse) {
		t.Fatalf("unusable response: err = %v", err)
	}
}
