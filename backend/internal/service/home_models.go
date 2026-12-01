package service

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
)

type HomeModel struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
	GroupID  int64  `json:"group_id"`
}

// ListHomeModels returns concrete model IDs backed by an eligible upstream.
// A nil groups slice means a guest who can only bind publicly available standard groups.
func (s *ModelPlazaService) ListHomeModels(ctx context.Context, groups []Group) ([]HomeModel, error) {
	models := make([]HomeModel, 0)
	if groups == nil {
		active, err := s.groupRepo.ListActive(ctx)
		if err != nil {
			return nil, fmt.Errorf("list public model groups: %w", err)
		}
		for _, group := range active {
			if !group.IsExclusive && !group.IsSubscriptionType() {
				groups = append(groups, group)
			}
		}
	}
	if len(groups) == 0 {
		return models, nil
	}

	accounts, err := s.accountRepo.ListSchedulable(ctx)
	if err != nil {
		return nil, fmt.Errorf("list schedulable model accounts: %w", err)
	}
	if len(accounts) == 0 {
		return models, nil
	}
	accountsByGroup := make(map[int64][]*Account)
	for i := range accounts {
		account := &accounts[i]
		for _, groupID := range account.GroupIDs {
			accountsByGroup[groupID] = append(accountsByGroup[groupID], account)
		}
	}
	channels, err := s.channelRepo.ListAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list configured model channels: %w", err)
	}
	modelsByGroup := make(map[int64][]SupportedModel)
	for i := range channels {
		channel := &channels[i]
		if channel.Status != StatusActive {
			continue
		}
		supported := channel.SupportedModels()
		for _, groupID := range channel.GroupIDs {
			modelsByGroup[groupID] = append(modelsByGroup[groupID], supported...)
		}
	}

	type modelKey struct{ platform, name string }
	seen := make(map[modelKey]bool)
	for i := range groups {
		group := &groups[i]
		groupAccounts := accountsByGroup[group.ID]
		if len(groupAccounts) == 0 {
			continue
		}
		candidates := make(map[string]bool)
		for _, model := range modelsByGroup[group.ID] {
			if group.Platform == PlatformComposite || model.Platform == group.Platform {
				candidates[model.Name] = true
			}
		}
		for _, account := range groupAccounts {
			if group.Platform == PlatformComposite || account.Platform == group.Platform || mixedListingAccountAllowed(group.Platform, account) {
				for name := range account.GetModelMapping() {
					candidates[name] = true
				}
			}
		}
		if group.Platform == PlatformComposite {
			explicit, err := s.composite.ListExactPublicModels(ctx, group.ID, "", false)
			if err != nil {
				return nil, fmt.Errorf("list composite model routes: %w", err)
			}
			for _, name := range explicit {
				candidates[name] = true
			}
		}
		names := make([]string, 0, len(candidates))
		for name := range candidates {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			name = strings.TrimSpace(name)
			if name == "" || strings.Contains(name, "*") || !group.ModelAllowlist.Allows(name) {
				continue
			}
			platform, available, err := s.homeModelPlatform(ctx, group, groupAccounts, name)
			if err != nil {
				return nil, err
			}
			key := modelKey{platform: platform, name: strings.ToLower(name)}
			if !available || seen[key] {
				continue
			}
			seen[key] = true
			models = append(models, HomeModel{Name: name, Platform: platform, GroupID: group.ID})
		}
	}
	sort.Slice(models, func(i, j int) bool {
		if models[i].Platform != models[j].Platform {
			return models[i].Platform < models[j].Platform
		}
		return models[i].Name < models[j].Name
	})
	return models, nil
}

func (s *ModelPlazaService) homeModelPlatform(ctx context.Context, group *Group, accounts []*Account, name string) (string, bool, error) {
	platform := group.Platform
	upstream := name
	if platform == PlatformComposite {
		// An explicit route can be specific to one API protocol.
		for _, endpoint := range []string{
			CompositeRouteEndpointAny, CompositeRouteEndpointChatCompletions, CompositeRouteEndpointResponses,
			CompositeRouteEndpointMessages, CompositeRouteEndpointGemini, CompositeRouteEndpointImages,
			CompositeRouteEndpointEmbeddings,
		} {
			route, err := s.composite.Resolve(ctx, group.ID, name, endpoint)
			if err != nil {
				return "", false, fmt.Errorf("resolve composite model route: %w", err)
			}
			if route.Matched && slices.ContainsFunc(accounts, func(account *Account) bool {
				return account.Platform == route.TargetPlatform && s.homeAccountSupportsModel(ctx, group, account, route.UpstreamModel)
			}) {
				return route.TargetPlatform, true, nil
			}
		}
		return "", false, nil
	}
	available := slices.ContainsFunc(accounts, func(account *Account) bool {
		eligible := account.Platform == platform ||
			mixedListingAccountAllowed(platform, account) && mixedListingModelAllowed(platform, upstream)
		return eligible && s.homeAccountSupportsModel(ctx, group, account, upstream)
	})
	return platform, available, nil
}

func (s *ModelPlazaService) homeAccountSupportsModel(ctx context.Context, group *Group, account *Account, name string) bool {
	if (group.RequirePrivacySet && !account.IsPrivacySet()) ||
		(group.RequireOAuthOnly && groupSupportsOAuthOnlyFilter(group.Platform) && account.Type == AccountTypeAPIKey) ||
		(account.SupportsAccountQuota() && account.IsQuotaExceeded()) {
		return false
	}
	if s.channelService == nil {
		return account.IsModelSupported(name)
	}
	mapping := s.channelService.ResolveChannelMapping(ctx, group.ID, name)
	if !account.IsModelSupported(mapping.MappedModel) {
		return false
	}
	billingModel := billingModelForRestriction(mapping.BillingModelSource, name, mapping.MappedModel)
	if billingModel == "" {
		billingModel = account.GetMappedModel(mapping.MappedModel)
	}
	return !s.channelService.IsModelRestricted(ctx, group.ID, billingModel)
}
