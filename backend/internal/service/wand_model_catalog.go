package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	wandModelsHost          = "api.wandapi.com"
	wandModelsEndpoint      = "https://" + wandModelsHost + "/v1/models"
	wandModelsSettingPrefix = "wand_model_catalog_"
	wandModelsTimeout       = 20 * time.Second
)

// WandModelCatalog records what the upstream advertised for this account.
// It is separate from the account's routes and the retail pricing catalog.
type WandModelCatalog struct {
	Models                    []string  `json:"models"`
	SyncedAt                  time.Time `json:"synced_at"`
	MissingFromPricingCatalog []string  `json:"missing_from_pricing_catalog"`
}

// wandCatalogAccount restricts catalog reads and refreshes to accounts configured
// for WandAPI. The probe itself always sends credentials to the canonical URL.
func (s *AccountTestService) wandCatalogAccount(ctx context.Context, id int64) (*Account, error) {
	if s == nil || s.accountRepo == nil {
		return nil, newUpstreamModelSyncInternalError("WandAPI catalog service is not configured", nil)
	}
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if account == nil {
		return nil, ErrAccountNotFound
	}
	baseURL := account.GetCredential("base_url")
	if account.IsAdaptiveAPIProtocol() {
		baseURL = account.GetOpenAIBaseURL()
	}
	endpoint, err := url.Parse(strings.TrimSpace(baseURL))
	if (account.Type != AccountTypeAPIKey && account.Type != AccountTypeUpstream) || err != nil ||
		endpoint.Scheme != "https" || endpoint.User != nil || !strings.EqualFold(endpoint.Hostname(), wandModelsHost) ||
		(endpoint.Port() != "" && endpoint.Port() != "443") {
		return nil, newUpstreamModelSyncConfigError("Expected a WandAPI API-key account using https://api.wandapi.com", nil)
	}
	return account, nil
}

func (s *AccountTestService) GetWandModelCatalog(ctx context.Context, id int64) (*WandModelCatalog, error) {
	if s == nil || s.settingService == nil || s.settingService.settingRepo == nil {
		return nil, newUpstreamModelSyncInternalError("WandAPI catalog service is not configured", nil)
	}
	if _, err := s.wandCatalogAccount(ctx, id); err != nil {
		return nil, err
	}
	body, err := s.settingService.settingRepo.GetValue(ctx, wandModelsSettingPrefix+strconv.FormatInt(id, 10))
	if errors.Is(err, ErrSettingNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, newUpstreamModelSyncInternalError("Failed to read saved WandAPI catalog", err)
	}
	var catalog WandModelCatalog
	if err := json.Unmarshal([]byte(body), &catalog); err != nil {
		return nil, newUpstreamModelSyncInternalError("Failed to read saved WandAPI catalog", err)
	}
	catalog.MissingFromPricingCatalog = wandModelsMissingFromPricing(catalog.Models)
	return &catalog, nil
}

func (s *AccountTestService) RefreshWandModelCatalog(ctx context.Context, id int64) (*WandModelCatalog, error) {
	if s == nil || s.httpUpstream == nil || s.settingService == nil || s.settingService.settingRepo == nil {
		return nil, newUpstreamModelSyncInternalError("WandAPI catalog service is not configured", nil)
	}
	result, err, _ := s.wandModelCatalogRefresh.Do(strconv.FormatInt(id, 10), func() (any, error) {
		ctx, cancel := context.WithTimeout(ctx, wandModelsTimeout)
		defer cancel()
		return s.refreshWandModelCatalog(ctx, id)
	})
	if err != nil {
		return nil, err
	}
	catalog, ok := result.(*WandModelCatalog)
	if !ok || catalog == nil {
		return nil, newUpstreamModelSyncInternalError("Invalid WandAPI catalog refresh result", nil)
	}
	return catalog, nil
}

func (s *AccountTestService) refreshWandModelCatalog(ctx context.Context, id int64) (*WandModelCatalog, error) {
	account, err := s.wandCatalogAccount(ctx, id)
	if err != nil {
		return nil, err
	}
	key := strings.TrimSpace(account.GetCredential("api_key"))
	if key == "" {
		return nil, newUpstreamModelSyncConfigError("The WandAPI account has no API key", nil)
	}
	ctx = WithHTTPUpstreamRedirectsDisabled(ctx)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wandModelsEndpoint, nil)
	if err != nil {
		return nil, newUpstreamModelSyncInternalError("Failed to create WandAPI model list request", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	body, err := s.readUpstreamModelsResponse(req, account)
	if err != nil {
		return nil, err
	}
	models, err := extractUpstreamModelIDsWithSelector(body, func(entry upstreamModelEntry) string {
		return entry.ID
	})
	if err != nil {
		return nil, newUpstreamModelSyncUpstreamError("Invalid WandAPI model list response", err)
	}
	if len(models) == 0 {
		return nil, newUpstreamModelSyncUpstreamError("WandAPI returned no model IDs", nil)
	}

	catalog := &WandModelCatalog{
		Models:                    models,
		SyncedAt:                  time.Now().UTC(),
		MissingFromPricingCatalog: wandModelsMissingFromPricing(models),
	}
	snapshot, err := json.Marshal(catalog)
	if err != nil {
		return nil, newUpstreamModelSyncInternalError("Failed to encode WandAPI model catalog", err)
	}
	if err := s.settingService.settingRepo.Set(ctx, wandModelsSettingPrefix+strconv.FormatInt(id, 10), string(snapshot)); err != nil {
		return nil, newUpstreamModelSyncInternalError("Failed to save WandAPI model catalog", err)
	}
	return catalog, nil
}

func wandModelsMissingFromPricing(models []string) []string {
	missing := make([]string, 0)
	for _, model := range models {
		if _, found := wandRetailCatalog[strings.ToLower(model)]; !found {
			missing = append(missing, model)
		}
	}
	return missing
}
