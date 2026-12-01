package service

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strings"
)

//go:embed yuyiPricingCatalog.json
var wandRetailCatalogJSON []byte

type wandChargeKey struct {
	kind string
	unit string
}

type wandRetailPrices map[wandChargeKey]float64

const (
	wandPerMillionTokens = "per_M_tokens"
	wandPerThousandCalls = "per_k_calls"
	wandPerTokenHour     = "per_M_tokens_per_hour"
	wandPerImage         = "per_image"
	wandPerSecond        = "per_second"
)

var wandRetailCatalog = parseWandRetailCatalog(wandRetailCatalogJSON)

func parseWandRetailCatalog(data []byte) map[string]wandRetailPrices {
	var catalog struct {
		Models []struct {
			ID      string
			Charges []struct {
				Type    string
				Unit    string
				Billing struct {
					Sale *float64
				}
			}
		}
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		panic(fmt.Errorf("load model plaza retail prices: %w", err))
	}
	prices := make(map[string]wandRetailPrices, len(catalog.Models))
	for _, model := range catalog.Models {
		id := strings.ToLower(strings.TrimSpace(model.ID))
		if id == "" || prices[id] != nil || len(model.Charges) == 0 {
			panic(fmt.Sprintf("invalid model plaza pricing entry %q", model.ID))
		}
		rates := make(wandRetailPrices, len(model.Charges))
		for _, charge := range model.Charges {
			key := wandChargeKey{charge.Type, charge.Unit}
			sale := charge.Billing.Sale
			_, duplicate := rates[key]
			if key.kind == "" || key.unit == "" || duplicate || sale == nil || *sale < 0 {
				panic(fmt.Sprintf("invalid model plaza price for %q: %v", model.ID, key))
			}
			rates[key] = *sale
		}
		prices[id] = rates
	}
	return prices
}

func wandPricesForRequest(account *Account, model, upstreamModel string) wandRetailPrices {
	if !isWandPricingAccount(account) {
		return nil
	}
	id := strings.ToLower(upstreamSentModel(model, upstreamModel))
	// Wand lists this model by its canonical API ID. These are legacy names
	// for the same Flash model, rather than family or substring matches.
	switch id {
	case "deepseek-v4-flash", "deepseek-v4.1-flash", "deepseek-flash[1m]":
		id = "deepseek-flash"
	}
	return wandRetailCatalog[id]
}

func isWandPricingAccount(account *Account) bool {
	if account == nil || (account.Type != AccountTypeAPIKey && account.Type != AccountTypeUpstream) {
		return false
	}
	isWandURL := func(raw string) bool {
		endpoint, err := url.Parse(strings.TrimSpace(raw))
		return err == nil && endpoint.Scheme == "https" && endpoint.User == nil &&
			strings.EqualFold(endpoint.Hostname(), "api.wandapi.com")
	}
	if account.IsAdaptiveAPIProtocol() {
		// A single adaptive account can target different hosts by protocol.
		return isWandURL(account.GetCNProtocolBaseURL(APIProtocolChatCompletions)) &&
			isWandURL(account.GetCNProtocolBaseURL(APIProtocolAnthropic)) &&
			isWandURL(account.GetCNProtocolBaseURL(APIProtocolResponses))
	}
	return isWandURL(account.GetCredential("base_url"))
}

func (p wandRetailPrices) storageCost(tokenHours float64) (float64, bool) {
	rate, ok := p[wandChargeKey{"cache_storage", wandPerTokenHour}]
	return tokenHours * rate / 1_000_000, ok
}

type wandUsage struct {
	tokens            UsageTokens
	searchCalls       int
	storageTokenHours float64
	imageCount        int
	imageSize         string
	videoCount        int
	videoSeconds      int
	videoResolution   string
}

// calculateWandRetailCost uses the final balance-denominated prices, with no
// group, user, service-tier or time multiplier. Return nil when reported usage
// cannot be priced from this model's published rates and use the existing policy.
func calculateWandRetailCost(prices wandRetailPrices, usage wandUsage) *CostBreakdown {
	if prices == nil {
		return nil
	}
	tokens := usage.tokens
	tokenRate := func(kind string) float64 {
		return prices[wandChargeKey{kind, wandPerMillionTokens}] / 1_000_000
	}
	isPriced := func(kind string, count int) bool {
		_, ok := prices[wandChargeKey{kind, wandPerMillionTokens}]
		return count <= 0 || ok
	}

	// The two gateways already normalize cache hits/writes out of ordinary
	// input. Split cached image inputs and output modalities using those buckets.
	imageInput := min(max(tokens.ImageInputTokens, 0), max(tokens.InputTokens, 0))
	imageCacheRead := min(max(tokens.ImageCacheReadTokens, 0), max(tokens.CacheReadTokens, 0))
	imageOutput := max(tokens.ImageOutputTokens, 0)
	_, hasImageInput := prices[wandChargeKey{"image_input", wandPerMillionTokens}]
	_, hasImageCacheRead := prices[wandChargeKey{"image_cache_read", wandPerMillionTokens}]
	if !hasImageInput {
		imageInput = 0 // A single published prompt rate applies to all input tokens.
	}
	if !hasImageCacheRead {
		imageCacheRead = 0
	}

	cost := &CostBreakdown{BillingMode: string(BillingModeToken)}
	if usage.imageCount > 0 {
		if rate, ok := prices.imageOutputRate(usage.imageSize); ok {
			cost.ImageOutputCost = float64(usage.imageCount) * rate
			cost.BillingMode = string(BillingModeImage)
			tokens.OutputTokens = 0
			imageOutput = 0
		} else if imageOutput == 0 {
			return nil // Never turn unreported image tokens into a zero-price image.
		}
	}
	if usage.videoCount > 0 {
		rate, ok := prices.videoOutputRate(usage.videoResolution)
		if !ok {
			return nil
		}
		seconds := NormalizeVideoBillingDurationSecondsOrDefault(usage.videoSeconds)
		cost.OutputCost = float64(usage.videoCount) * float64(seconds) * rate
		cost.BillingMode = string(BillingModeVideo)
		tokens.OutputTokens = 0
	}

	textInput := max(tokens.InputTokens-imageInput, 0)
	textOutput := max(tokens.OutputTokens-imageOutput, 0)
	textCacheRead := max(tokens.CacheReadTokens-imageCacheRead, 0)
	if !isPriced("prompt", textInput) || !isPriced("completion", textOutput) ||
		!isPriced("cache_read", textCacheRead) || !isPriced("image_output", imageOutput) {
		return nil
	}
	cost.InputCost = float64(textInput) * tokenRate("prompt")
	cost.ImageInputCost = float64(imageInput) * tokenRate("image_input")
	cost.OutputCost += float64(textOutput) * tokenRate("completion")
	cost.ImageOutputCost += float64(imageOutput) * tokenRate("image_output")
	cost.CacheReadCost = float64(textCacheRead)*tokenRate("cache_read") + float64(imageCacheRead)*tokenRate("image_cache_read")

	cacheWrite, ok := prices.cacheWriteCost(tokens)
	if !ok {
		return nil
	}
	cost.CacheCreationCost = cacheWrite
	cost.TotalCost = cost.InputCost + cost.ImageInputCost + cost.OutputCost +
		cost.ImageOutputCost + cost.CacheReadCost + cost.CacheCreationCost

	if usage.searchCalls > 0 {
		rate, ok := prices[wandChargeKey{"web_search", wandPerThousandCalls}]
		if !ok {
			return nil
		}
		cost.TotalCost += float64(usage.searchCalls) * rate / 1_000
	}
	if usage.storageTokenHours > 0 {
		storageCost, ok := prices.storageCost(usage.storageTokenHours)
		if !ok || math.IsInf(storageCost, 0) || math.IsNaN(storageCost) {
			return nil
		}
		cost.TotalCost += storageCost
	}
	cost.ActualCost = cost.TotalCost
	return cost
}

func (p wandRetailPrices) cacheWriteCost(tokens UsageTokens) (float64, bool) {
	if tokens.CacheCreationTokens <= 0 {
		return 0, true
	}
	short, hasShort := p[wandChargeKey{"cache_write", wandPerMillionTokens}]
	long, hasLong := p[wandChargeKey{"cache_write_12h", wandPerMillionTokens}]
	if hasShort {
		if hasLong {
			write12h := min(max(tokens.CacheCreation12hTokens, 0), tokens.CacheCreationTokens)
			writeShort := tokens.CacheCreationTokens - write12h
			return (float64(writeShort)*short + float64(write12h)*long) / 1_000_000, true
		}
		return float64(tokens.CacheCreationTokens) * short / 1_000_000, true
	}
	price5m, has5m := p[wandChargeKey{"cache_write_5m", wandPerMillionTokens}]
	price1h, has1h := p[wandChargeKey{"cache_write_1h", wandPerMillionTokens}]
	tokens5m, tokens1h := allocateCacheCreationBillingTokens(tokens)
	if (tokens5m > 0 && !has5m) || (tokens1h > 0 && !has1h) {
		return 0, false
	}
	return (float64(tokens5m)*price5m + float64(tokens1h)*price1h) / 1_000_000, true
}

func (p wandRetailPrices) imageOutputRate(size string) (float64, bool) {
	var charge string
	switch NormalizeImageBillingTierOrDefault(size) {
	case ImageBillingSize1K:
		charge = "image_output_1024px"
	case ImageBillingSize2K:
		charge = "image_output_2048px"
	}
	if rate, ok := p[wandChargeKey{charge, wandPerImage}]; ok {
		return rate, true
	}
	rate, ok := p[wandChargeKey{"image_output", wandPerImage}]
	return rate, ok
}

func (p wandRetailPrices) videoOutputRate(resolution string) (float64, bool) {
	tier := NormalizeVideoBillingResolutionOrDefault(resolution)
	if tier != VideoBillingResolution480P {
		if rate, ok := p[wandChargeKey{"video_output_" + tier, wandPerSecond}]; ok {
			return rate, true
		}
	}
	rate, ok := p[wandChargeKey{"video_output", wandPerSecond}]
	return rate, ok
}

func (s *GatewayService) wandRecordUsageCost(account *Account, result *ForwardResult) (*CostBreakdown, wandRetailPrices) {
	prices := wandPricesForRequest(account, result.Model, result.UpstreamModel)
	if result.AudioUsage != nil {
		return nil, prices
	}
	cost := calculateWandRetailCost(prices, wandUsage{
		tokens: result.Usage.billingUsageTokens(), searchCalls: result.SearchCount,
		storageTokenHours: result.CacheStorageTokenHours, imageCount: result.ImageCount, imageSize: result.ImageSize,
	})
	return cost, prices
}

func (s *OpenAIGatewayService) wandRecordUsageCost(account *Account, result *OpenAIForwardResult, tokens UsageTokens) *CostBreakdown {
	if result.AudioUsage != nil {
		return nil
	}
	prices := wandPricesForRequest(account, result.Model, result.UpstreamModel)
	return calculateWandRetailCost(prices, wandUsage{
		tokens: tokens, searchCalls: max(result.SearchCount, result.WebSearchCalls),
		imageCount: result.ImageCount, imageSize: result.ImageSize,
		videoCount: result.VideoCount, videoSeconds: result.VideoDurationSeconds, videoResolution: result.VideoResolution,
	})
}
