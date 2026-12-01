//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWandNativeGatewayDebitsModelPlazaPrice(t *testing.T) {
	logs := &openAIRecordUsageLogRepoStub{}
	billing := &openAIRecordUsageBillingRepoStub{}
	svc := newGatewayRecordUsageServiceWithBillingRepoForTest(logs, billing, nil, nil)
	group := &Group{ID: 1, RateMultiplier: 3}
	user := &User{ID: 2}
	account := &Account{ID: 3, Platform: PlatformAnthropic, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://api.wandapi.com"}}
	input := &RecordUsageInput{
		APIKey: &APIKey{ID: 4, GroupID: &group.ID, Group: group}, User: user, Account: account,
		Result: &ForwardResult{
			RequestID: "wand-native", Model: "claude-opus-4-6", UpstreamModel: "claude-fable-5",
			Usage: ClaudeUsage{
				InputTokens: 1_000_000, OutputTokens: 1_000_000, CacheReadInputTokens: 1_000_000,
				CacheCreationInputTokens: 2_000_000, CacheCreation5mTokens: 1_000_000, CacheCreation1hTokens: 1_000_000,
			},
		},
		ChannelUsageFields: ChannelUsageFields{BillingModelSource: BillingModelSourceRequested, OriginalModel: "claude-opus-4-6"},
	}
	const want = 19.20 + 96.00 + 1.92 + 24.00 + 38.40
	require.InDelta(t, want, svc.QuoteUsageCost(context.Background(), input), 1e-9)
	require.NoError(t, svc.RecordUsage(context.Background(), input))
	require.InDelta(t, want, billing.lastCmd.BalanceCost, 1e-9)
	require.InDelta(t, want, logs.lastLog.ActualCost, 1e-9)
	require.InDelta(t, 62.40, logs.lastLog.CacheCreationCost, 1e-9)
	require.Equal(t, 1.0, logs.lastLog.RateMultiplier)
}

func TestWandOpenAIGatewayDebitsModelPlazaPrice(t *testing.T) {
	logs := &openAIRecordUsageLogRepoStub{}
	billing := &openAIRecordUsageBillingRepoStub{}
	svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(logs, billing, nil, nil, nil)
	group := &Group{ID: 1, Platform: PlatformOpenAI, RateMultiplier: 7}
	account := &Account{ID: 3, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://api.wandapi.com/v1"}}
	priority := "priority"
	input := &OpenAIRecordUsageInput{
		APIKey: &APIKey{ID: 4, GroupID: &group.ID, Group: group}, User: &User{ID: 2}, Account: account,
		Result: &OpenAIForwardResult{
			RequestID: "wand-openai", Model: "gpt-6.2-sol", ServiceTier: &priority, SearchCount: 1,
			Usage: OpenAIUsage{
				InputTokens: 4_000_000, OutputTokens: 1_000_000, CacheReadInputTokens: 1_000_000,
				CacheCreationInputTokens: 2_000_000, CacheCreation30mInputTokens: 1_000_000, CacheCreation12hInputTokens: 1_000_000,
			},
		},
	}
	const want = .96 + 4.8 + .048 + 1.2 + 2.4 + .0048
	require.NoError(t, svc.RecordUsage(context.Background(), input))
	require.InDelta(t, want, billing.lastCmd.BalanceCost, 1e-9)
	require.InDelta(t, want, logs.lastLog.ActualCost, 1e-9)
	require.Equal(t, 1_000_000, logs.lastLog.InputTokens)
	require.Equal(t, 1.0, logs.lastLog.RateMultiplier)
}

func TestWandRetailPriceScope(t *testing.T) {
	for _, endpoint := range []string{"https://api.deepseek.com", "https://api.wandapi.com.example.org", "https://api.wandapi.com@another.example", "http://api.wandapi.com"} {
		account := &Account{Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": endpoint}}
		require.Nil(t, wandPricesForRequest(account, "deepseek-flash", ""), endpoint)
	}
	account := &Account{Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://api.wandapi.com/v1"}}
	prices := wandPricesForRequest(account, "deepseek-v4-flash", "")
	cost := calculateWandRetailCost(prices, wandUsage{tokens: UsageTokens{
		InputTokens: 1_000_000, OutputTokens: 1_000_000, CacheReadTokens: 1_000_000,
	}})
	require.InDelta(t, .72+2.88+.0144, cost.ActualCost, 1e-9)
	require.Nil(t, wandPricesForRequest(account, "deepseek-flash", "unlisted-model"))
	require.Nil(t, calculateWandRetailCost(prices, wandUsage{imageCount: 1}))
}

func TestWandRetailStorageAndMediaPrices(t *testing.T) {
	geminiPrices := wandRetailCatalog["gemini-3.6-flash"]
	storageCost := calculateWandRetailCost(geminiPrices, wandUsage{storageTokenHours: 2_000_000})
	require.InDelta(t, 2.40, storageCost.ActualCost, 1e-9)

	imageCost := calculateWandRetailCost(wandRetailCatalog["grok-imagine-image-2.0"], wandUsage{
		imageCount: 2, imageSize: "2048x2048",
	})
	require.InDelta(t, .144, imageCost.ActualCost, 1e-9)
	videoCost := calculateWandRetailCost(wandRetailCatalog["grok-imagine-video-1.5"], wandUsage{
		videoCount: 1, videoSeconds: 6, videoResolution: "1080p",
	})
	require.InDelta(t, 1.80, videoCost.ActualCost, 1e-9)

	tokenImageCost := calculateWandRetailCost(wandRetailCatalog["gpt-image-2"], wandUsage{imageCount: 1, tokens: UsageTokens{
		InputTokens: 2_000_000, ImageInputTokens: 1_000_000,
		CacheReadTokens: 2_000_000, ImageCacheReadTokens: 1_000_000,
		OutputTokens: 1_000_000, ImageOutputTokens: 1_000_000,
	}})
	require.InDelta(t, 4.8+7.68+1.2+1.92+28.8, tokenImageCost.ActualCost, 1e-9)
}
