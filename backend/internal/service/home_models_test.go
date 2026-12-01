//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type homeModelAccountRepo struct {
	AccountRepository
	accounts []Account
}

func (r homeModelAccountRepo) ListSchedulable(context.Context) ([]Account, error) {
	return r.accounts, nil
}

func TestHomeModelsUsesBindableGroupsAndEligibleAccounts(t *testing.T) {
	service := &ModelPlazaService{
		groupRepo: &stubGroupRepoForAvailable{activeGroups: []Group{
			{ID: 1, Platform: PlatformOpenAI, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"demo-chat", "unmapped", "demo-*"}}},
			{ID: 2, Platform: PlatformOpenAI, IsExclusive: true},
			{ID: 3, Platform: PlatformOpenAI, SubscriptionType: SubscriptionTypeSubscription},
			{ID: 4, Platform: PlatformOpenAI},
			{ID: 5, Platform: PlatformOpenAI},
		}},
		channelRepo: &mockChannelRepository{listAllFn: func(context.Context) ([]Channel, error) {
			return []Channel{{
				Status:       StatusActive,
				GroupIDs:     []int64{4, 5},
				ModelPricing: []ChannelModelPricing{{Platform: PlatformOpenAI, Models: []string{"channel-model"}}},
			}}, nil
		}},
		accountRepo: homeModelAccountRepo{accounts: []Account{
			{Platform: PlatformOpenAI, GroupIDs: []int64{1}, Credentials: map[string]any{
				"model_mapping": map[string]any{"demo-chat": "gpt-5", "denied": "gpt-5", "demo-*": "gpt-5"},
			}},
			{Platform: PlatformOpenAI, GroupIDs: []int64{2, 3}, Credentials: map[string]any{
				"model_mapping": map[string]any{"private-chat": "gpt-5"},
			}},
			{Platform: PlatformAnthropic, GroupIDs: []int64{4}},
			{Platform: PlatformOpenAI, GroupIDs: []int64{5}},
		}},
	}

	models, err := service.ListHomeModels(context.Background(), nil)
	require.NoError(t, err)
	require.Equal(t, []HomeModel{
		{Name: "channel-model", Platform: PlatformOpenAI, GroupID: 5},
		{Name: "demo-chat", Platform: PlatformOpenAI, GroupID: 1},
	}, models)

	models, err = service.ListHomeModels(context.Background(), []Group{{ID: 2, Platform: PlatformOpenAI, IsExclusive: true}})
	require.NoError(t, err)
	require.Equal(t, []HomeModel{{Name: "private-chat", Platform: PlatformOpenAI, GroupID: 2}}, models)

	models, err = service.ListHomeModels(context.Background(), []Group{})
	require.NoError(t, err)
	require.Empty(t, models)
}
