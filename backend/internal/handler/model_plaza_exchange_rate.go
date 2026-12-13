package handler

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
	"golang.org/x/net/html"
)

const (
	bocExchangeRateURL      = "https://www.boc.cn/sourcedb/whpj/"
	plazaExchangeRefresh    = 5 * time.Minute
	plazaExchangeRetryDelay = time.Minute
	plazaExchangeMaxStale   = 24 * time.Hour
)

var plazaExchangeHTTPClient = &http.Client{Timeout: 4 * time.Second}

type plazaExchangeRate struct {
	USDToCNY    float64   `json:"usd_to_cny"`
	PublishedAt time.Time `json:"published_at"`
}

type plazaExchangeRateCache struct {
	mu          sync.Mutex
	rate        *plazaExchangeRate
	lastSuccess time.Time
	refreshAt   time.Time
}

// GetExchangeRate returns a display-only USD/CNY rate for original prices.
func (h *ModelPlazaHandler) GetExchangeRate(c *gin.Context) {
	if h.settingService == nil {
		response.NotFound(c, "Model plaza is not enabled")
		return
	}
	ctx := c.Request.Context()
	runtime := h.settingService.GetModelPlazaRuntime(ctx)
	if !runtime.Enabled {
		response.NotFound(c, "Model plaza is not enabled")
		return
	}
	if _, authed := middleware.GetAuthSubjectFromContext(c); runtime.RequireAuth && !authed {
		response.Unauthorized(c, "Authentication required")
		return
	}
	c.Header("Cache-Control", "private, max-age=60")
	response.Success(c, h.exchangeRate.get(ctx))
}

func (cache *plazaExchangeRateCache) get(ctx context.Context) *plazaExchangeRate {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	if !time.Now().Before(cache.refreshAt) {
		// This refresh serves all visitors, even if the triggering request disconnects.
		rate, err := fetchPlazaExchangeRate(context.WithoutCancel(ctx))
		now := time.Now()
		if err == nil {
			cache.rate = rate
			cache.lastSuccess = now
			cache.refreshAt = now.Add(plazaExchangeRefresh)
		} else {
			cache.refreshAt = now.Add(plazaExchangeRetryDelay)
		}
	}
	if time.Since(cache.lastSuccess) > plazaExchangeMaxStale {
		return nil
	}
	return cache.rate
}

func fetchPlazaExchangeRate(ctx context.Context) (*plazaExchangeRate, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, bocExchangeRateURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := plazaExchangeHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("exchange rate page unavailable")
	}
	return parseBOCExchangeRate(io.LimitReader(resp.Body, 512<<10))
}

func parseBOCExchangeRate(body io.Reader) (*plazaExchangeRate, error) {
	page, err := html.Parse(body)
	if err != nil {
		return nil, err
	}
	for row := range page.Descendants() {
		if row.Type != html.ElementNode || row.Data != "tr" {
			continue
		}
		var cells []string
		for cell := range row.ChildNodes() {
			if cell.Type != html.ElementNode || cell.Data != "td" {
				continue
			}
			var value strings.Builder
			for node := range cell.Descendants() {
				if node.Type == html.TextNode {
					_, _ = value.WriteString(node.Data)
				}
			}
			cells = append(cells, strings.TrimSpace(value.String()))
		}
		if len(cells) < 7 || cells[0] != "美元" {
			continue
		}
		buy, buyErr := strconv.ParseFloat(cells[1], 64)
		sell, sellErr := strconv.ParseFloat(cells[3], 64)
		if buyErr != nil || sellErr != nil || !(buy > 0 && sell >= buy) || math.IsInf(sell, 0) {
			return nil, errors.New("invalid USD exchange rate")
		}
		at, err := time.ParseInLocation("2006/01/02 15:04:05", cells[6], time.FixedZone("CST", 8*60*60))
		if err != nil {
			return nil, err
		}
		// The published cashless buy and sell quotes are in CNY per 100 USD.
		return &plazaExchangeRate{USDToCNY: buy/200 + sell/200, PublishedAt: at}, nil
	}
	return nil, errors.New("USD exchange rate missing")
}
