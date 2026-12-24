package rate_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chetansinghsajwan/whetstone/cli/internal/rate"
)

func serve(t *testing.T, status int, body string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestFetchReadsTheRateAndItsDate(t *testing.T) {
	url := serve(t, http.StatusOK, `{"date": "2026-12-21", "rates": {"INR": 92.38}}`)

	got, err := rate.Fetch(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}

	if got.USDINR != 92.38 || got.AsOf != "2026-12-21" {
		t.Fatalf("rate = %+v", got)
	}
	if want := "1 USD = 92.38 INR (frankfurter.dev, 2026-12-21)"; got.Describe() != want {
		t.Fatalf("Describe = %q, want %q", got.Describe(), want)
	}
}

func TestFetchFailsOnABadReply(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"status":   {http.StatusInternalServerError, "boom"},
		"not json": {http.StatusOK, "nope"},
		"no rate":  {http.StatusOK, `{"date": "2026-12-21", "rates": {}}`},
		"negative": {http.StatusOK, `{"date": "2026-12-21", "rates": {"INR": -1}}`},
		"no date":  {http.StatusOK, `{"rates": {"INR": 90}}`},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := rate.Fetch(context.Background(), serve(t, tc.status, tc.body)); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

func TestDescribeAGivenRateHasNoDate(t *testing.T) {
	got := rate.Rate{USDINR: 90, Source: "--usd-inr"}.Describe()

	if !strings.HasSuffix(got, "(--usd-inr)") {
		t.Fatalf("Describe = %q", got)
	}
}
