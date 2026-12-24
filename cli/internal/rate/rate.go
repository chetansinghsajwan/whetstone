// Package rate fetches the USD to INR exchange rate when a run starts, so no rate is hardcoded.
package rate

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// URL serves the European Central Bank's reference rates. It needs no key and has no INR gap.
const URL = "https://api.frankfurter.dev/v1/latest?base=USD&symbols=INR"

const timeout = 10 * time.Second

// Rate is rupees per US dollar, and where the number came from.
type Rate struct {
	USDINR float64
	// AsOf is the date the rate is for, empty when the user gave the rate.
	AsOf   string
	Source string
}

// Describe writes the rate for a report.
func (r Rate) Describe() string {
	origin := r.Source
	if r.AsOf != "" {
		origin = r.Source + ", " + r.AsOf
	}
	return fmt.Sprintf("1 USD = %.2f INR (%s)", r.USDINR, origin)
}

// Fetch asks the rate API at url for today's USD to INR rate.
func Fetch(ctx context.Context, url string) (Rate, error) {
	slog.Info("exchange rate fetch started", "url", url)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return Rate{}, fmt.Errorf("cannot fetch the exchange rate from %s: %w", url, err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Rate{}, fmt.Errorf("cannot fetch the exchange rate from %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return Rate{}, fmt.Errorf("cannot fetch the exchange rate from %s: status %s", url, resp.Status)
	}
	var reply struct {
		Date  string             `json:"date"`
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return Rate{}, fmt.Errorf("the exchange rate reply from %s is not JSON: %w", url, err)
	}
	if reply.Rates["INR"] <= 0 || reply.Date == "" {
		return Rate{}, fmt.Errorf("the exchange rate reply from %s has no positive INR rate and date", url)
	}
	return Rate{USDINR: reply.Rates["INR"], AsOf: reply.Date, Source: "frankfurter.dev"}, nil
}
