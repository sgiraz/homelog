package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sgiraz/homelog/internal/apierr"
)

// ExchangeHandler handles currency exchange rate requests
type ExchangeHandler struct {
	urls []string
}

// NewExchangeHandler creates a new ExchangeHandler
func NewExchangeHandler() *ExchangeHandler {
	return &ExchangeHandler{urls: exchangeRateURLs()}
}

// ExchangeRateResponse is the response for exchange rate queries
type ExchangeRateResponse struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Rate   float64 `json:"rate"`
	Amount float64 `json:"amount"`
	Result float64 `json:"result"`
}

// cached rate entry
type cachedRate struct {
	rate      float64
	fetchedAt time.Time
}

var (
	rateCache    sync.Map
	rateCacheTTL = 24 * time.Hour
)

// frankfurterResponse is the response from api.frankfurter.app, or from any
// same-shape source in EXCHANGE_RATE_URLS
type frankfurterResponse struct {
	Amount float64            `json:"amount"`
	Base   string             `json:"base"`
	Rates  map[string]float64 `json:"rates"`
}

// GetRate - GET /api/v1/exchange-rate?from=JPY&to=EUR&amount=1000
func (h *ExchangeHandler) GetRate(c *gin.Context) {
	from := c.Query("from")
	to := c.Query("to")
	amountStr := c.DefaultQuery("amount", "1")

	if from == "" || to == "" {
		apierr.Fail(c, http.StatusBadRequest, "exchange_params_required", "Both currencies are required")
		return
	}

	if from == to {
		amount, _ := strconv.ParseFloat(amountStr, 64)
		c.JSON(http.StatusOK, ExchangeRateResponse{
			From: from, To: to, Rate: 1, Amount: amount, Result: amount,
		})
		return
	}

	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		apierr.Fail(c, http.StatusBadRequest, "invalid_amount", "Invalid amount")
		return
	}

	// Check cache
	cacheKey := from + "→" + to
	if cached, ok := rateCache.Load(cacheKey); ok {
		entry := cached.(cachedRate)
		if time.Since(entry.fetchedAt) < rateCacheTTL {
			result := amount * entry.rate
			c.JSON(http.StatusOK, ExchangeRateResponse{
				From: from, To: to, Rate: entry.rate, Amount: amount, Result: result,
			})
			return
		}
	}

	fResp, err := fetchRates(&http.Client{Timeout: 5 * time.Second}, h.urls, from, to)
	if errors.Is(err, errUnusableRateResponse) {
		apierr.Fail(c, http.StatusServiceUnavailable, "exchange_service_error", "The exchange-rate service returned an unusable response.")
		return
	}
	if err != nil {
		apierr.Fail(c, http.StatusServiceUnavailable, "exchange_rate_unavailable", "The exchange rate is unavailable. Enter it manually.")
		return
	}

	rate, ok := fResp.Rates[to]
	if !ok {
		apierr.FailWith(c, http.StatusBadRequest, "currency_not_supported",
			fmt.Sprintf("Currency %q is not supported", to),
			map[string]string{"currency": to})
		return
	}

	// Cache the rate
	rateCache.Store(cacheKey, cachedRate{rate: rate, fetchedAt: time.Now()})

	result := amount * rate
	c.JSON(http.StatusOK, ExchangeRateResponse{
		From: from, To: to, Rate: rate, Amount: amount, Result: result,
	})
}

const defaultExchangeRateURL = "https://api.frankfurter.app/latest"

// errUnusableRateResponse means a source answered, but not with a rate table.
var errUnusableRateResponse = errors.New("unusable exchange-rate response")

// exchangeRateURLs returns the sources in the order they are tried. Only
// Frankfurter is contacted unless the operator sets EXCHANGE_RATE_URLS.
func exchangeRateURLs() []string {
	var urls []string
	for _, u := range strings.Split(os.Getenv("EXCHANGE_RATE_URLS"), ",") {
		if u = strings.TrimSpace(u); u != "" {
			urls = append(urls, u)
		}
	}
	if len(urls) == 0 {
		return []string{defaultExchangeRateURL}
	}
	return urls
}

// fetchRates returns the first usable answer from urls, or the error of the
// last source tried.
func fetchRates(client *http.Client, urls []string, from, to string) (*frankfurterResponse, error) {
	var lastErr error
	for _, base := range urls {
		fResp, err := fetchRate(client, base, from, to)
		if err == nil {
			return fResp, nil
		}
		log.Printf("WARN exchange-rate source %s failed: %v", base, err)
		lastErr = err
	}
	return nil, lastErr
}

func fetchRate(client *http.Client, base, from, to string) (*frankfurterResponse, error) {
	resp, err := client.Get(fmt.Sprintf("%s?from=%s&to=%s&amount=1", base, from, to))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exchange-rate source returned status %d", resp.StatusCode)
	}

	var fResp frankfurterResponse
	if err := json.NewDecoder(resp.Body).Decode(&fResp); err != nil {
		return nil, errUnusableRateResponse
	}
	return &fResp, nil
}
