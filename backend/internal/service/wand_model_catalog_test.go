package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type wandCatalogTestSettings struct {
	SettingRepository
	values map[string]string
	writes int
}

func (r *wandCatalogTestSettings) GetValue(_ context.Context, key string) (string, error) {
	value, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (r *wandCatalogTestSettings) Set(_ context.Context, key, value string) error {
	r.values[key] = value
	r.writes++
	return nil
}

func TestWandModelCatalogPreservesLastSuccess(t *testing.T) {
	ctx := context.Background()
	account := &Account{ID: 42, Platform: PlatformOpenAI, Type: AccountTypeAPIKey,
		Credentials: map[string]any{"base_url": "https://api.wandapi.com/v1", "api_key": "test-wand-key"}}
	reply := func(status int, body string) *http.Response {
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
	}
	upstream := &httpUpstreamRecorder{responses: []*http.Response{
		reply(http.StatusOK, `{"data":[{"id":"undiscovered-test-model"},{"id":"claude-fable-5"},{"id":"undiscovered-test-model"}]}`),
		reply(http.StatusOK, `{"data":[]}`),
		reply(http.StatusOK, `<html>temporary upstream error</html>`),
		reply(http.StatusServiceUnavailable, `{"error":"secret upstream body"}`),
	}}
	settings := &wandCatalogTestSettings{values: make(map[string]string)}
	svc := &AccountTestService{
		accountRepo:    &upstreamModelMetadataRepoStub{account: account},
		httpUpstream:   upstream,
		settingService: &SettingService{settingRepo: settings},
	}

	catalog, err := svc.GetWandModelCatalog(ctx, account.ID)
	require.NoError(t, err)
	require.Nil(t, catalog)
	require.Empty(t, upstream.requests)

	catalog, err = svc.RefreshWandModelCatalog(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"claude-fable-5", "undiscovered-test-model"}, catalog.Models)
	require.Equal(t, []string{"undiscovered-test-model"}, catalog.MissingFromPricingCatalog)
	require.False(t, catalog.SyncedAt.IsZero())
	require.Equal(t, http.MethodGet, upstream.lastReq.Method)
	require.Equal(t, wandModelsEndpoint, upstream.lastReq.URL.String())
	require.Equal(t, "Bearer test-wand-key", upstream.lastReq.Header.Get("Authorization"))
	require.True(t, HTTPUpstreamRedirectsDisabled(upstream.lastReq.Context()))
	require.NotContains(t, settings.values[wandModelsSettingPrefix+"42"], "test-wand-key")

	for range 3 {
		_, err = svc.RefreshWandModelCatalog(ctx, account.ID)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "secret upstream body")
	}
	stored, err := svc.GetWandModelCatalog(ctx, account.ID)
	require.NoError(t, err)
	require.Equal(t, catalog, stored)
	require.Equal(t, 1, settings.writes)

	account.Credentials["base_url"] = "https://api.wandapi.com.example.test/v1"
	_, err = svc.RefreshWandModelCatalog(ctx, account.ID)
	require.Error(t, err)
	require.Len(t, upstream.requests, 4)
}
