package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	ErrBYOKInvalid          = errors.New("invalid provider, API key, or model list")
	ErrBYOKKeyNotFound      = errors.New("API key not found")
	ErrBYOKNotEnabled       = errors.New("BYOK is disabled for this YuYi API key")
	ErrBYOKModelUnavailable = errors.New("model is not configured in BYOK")
	byokModelName           = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,127}$`)
)

type BYOKProvider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	ChatURL string `json:"-"`
}

var byokProviders = []BYOKProvider{
	{ID: "deepseek", Name: "DeepSeek", ChatURL: "https://api.deepseek.com/chat/completions"},
	{ID: "qwen", Name: "通义千问", ChatURL: "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions"},
	{ID: "zhipu", Name: "智谱 GLM", ChatURL: "https://open.bigmodel.cn/api/paas/v4/chat/completions"},
	{ID: "kimi", Name: "Kimi", ChatURL: "https://api.moonshot.cn/v1/chat/completions"},
	{ID: "ark", Name: "火山方舟 · 豆包", ChatURL: "https://ark.cn-beijing.volces.com/api/v3/chat/completions"},
	{ID: "minimax", Name: "MiniMax", ChatURL: "https://api.minimax.cn/v1/chat/completions"},
	{ID: "siliconflow", Name: "硅基流动", ChatURL: "https://api.siliconflow.cn/v1/chat/completions"},
	{ID: "openai", Name: "OpenAI · GPT", ChatURL: "https://api.openai.com/v1/chat/completions"},
	{ID: "anthropic", Name: "Anthropic · Claude", ChatURL: "https://api.anthropic.com/v1/chat/completions"},
	{ID: "gemini", Name: "Google · Gemini", ChatURL: "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions"},
	{ID: "grok", Name: "xAI · Grok", ChatURL: "https://api.x.ai/v1/chat/completions"},
}

func BYOKProviders() []BYOKProvider {
	return slices.Clone(byokProviders)
}

func findBYOKProvider(id string) (BYOKProvider, bool) {
	for _, provider := range byokProviders {
		if provider.ID == id {
			return provider, true
		}
	}
	return BYOKProvider{}, false
}

type BYOKCredential struct {
	Provider  string    `json:"provider"`
	Models    []string  `json:"models"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BYOKUsage struct {
	Requests           int64 `json:"requests"`
	MeteredRequests    int64 `json:"metered_requests"`
	Input              int64 `json:"input_tokens"`
	Output             int64 `json:"output_tokens"`
	Cached             int64 `json:"cache_read_tokens"`
	CacheReportedInput int64 `json:"cache_reported_input_tokens"`
}

type BYOKService struct {
	db      *sql.DB
	secrets SecretEncryptor
}

func NewBYOKService(db *sql.DB, secrets SecretEncryptor) *BYOKService {
	return &BYOKService{db: db, secrets: secrets}
}

func byokCredentialScope(userID int64, provider string) string {
	return fmt.Sprintf("byok:%d:%s:", userID, provider)
}

func (s *BYOKService) SaveCredential(ctx context.Context, userID int64, provider, key string, models []string) error {
	if _, ok := findBYOKProvider(provider); !ok || len(models) == 0 || len(models) > 50 {
		return ErrBYOKInvalid
	}
	if len(key) > 2048 || strings.ContainsFunc(key, func(r rune) bool { return r < 33 || r > 126 }) {
		return ErrBYOKInvalid
	}
	seen := make(map[string]bool, len(models))
	for _, model := range models {
		if !byokModelName.MatchString(model) || seen[model] {
			return ErrBYOKInvalid
		}
		seen[model] = true
	}
	encoded, err := json.Marshal(models)
	if err != nil {
		return err
	}
	if key == "" {
		res, err := s.db.ExecContext(ctx, `UPDATE byok_credentials SET models=$3, updated_at=NOW()
			WHERE user_id=$1 AND provider=$2`, userID, provider, string(encoded))
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err == nil && n == 0 {
			return ErrBYOKInvalid
		}
		return err
	}
	encrypted, err := s.secrets.Encrypt(byokCredentialScope(userID, provider) + key)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO byok_credentials (user_id, provider, encrypted_key, models)
		VALUES ($1,$2,$3,$4) ON CONFLICT (user_id,provider) DO UPDATE
		SET encrypted_key=EXCLUDED.encrypted_key, models=EXCLUDED.models, updated_at=NOW()`,
		userID, provider, encrypted, string(encoded))
	return err
}

func (s *BYOKService) DeleteCredential(ctx context.Context, userID int64, provider string) error {
	if _, ok := findBYOKProvider(provider); !ok {
		return ErrBYOKInvalid
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM byok_credentials WHERE user_id=$1 AND provider=$2", userID, provider)
	return err
}

func (s *BYOKService) Credentials(ctx context.Context, userID int64) ([]BYOKCredential, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT provider, models, updated_at FROM byok_credentials WHERE user_id=$1 ORDER BY provider", userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []BYOKCredential{}
	for rows.Next() {
		var credential BYOKCredential
		var models string
		if err := rows.Scan(&credential.Provider, &models, &credential.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(models), &credential.Models); err != nil {
			return nil, err
		}
		result = append(result, credential)
	}
	return result, rows.Err()
}

func (s *BYOKService) EnabledKeys(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT b.api_key_id FROM byok_api_keys b
		JOIN api_keys k ON k.id=b.api_key_id WHERE k.user_id=$1 AND k.deleted_at IS NULL AND b.enabled ORDER BY b.api_key_id`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	keys := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		keys = append(keys, id)
	}
	return keys, rows.Err()
}

func (s *BYOKService) SetKeyEnabled(ctx context.Context, userID, keyID int64, enabled bool) error {
	result, err := s.db.ExecContext(ctx, `INSERT INTO byok_api_keys (api_key_id, enabled)
		SELECT id, $3 FROM api_keys WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL
		ON CONFLICT (api_key_id) DO UPDATE SET enabled=EXCLUDED.enabled`, keyID, userID, enabled)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return ErrBYOKKeyNotFound
	}
	return err
}

func (s *BYOKService) CheckKey(ctx context.Context, userID, keyID int64) error {
	var enabled bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM byok_api_keys b
		JOIN api_keys k ON k.id=b.api_key_id WHERE k.id=$1 AND k.user_id=$2 AND k.deleted_at IS NULL AND b.enabled)`, keyID, userID).Scan(&enabled)
	if err == nil && !enabled {
		return ErrBYOKNotEnabled
	}
	return err
}

func (s *BYOKService) Resolve(ctx context.Context, userID int64, requested string) (BYOKProvider, string, string, error) {
	id, model, qualified := strings.Cut(requested, "/")
	provider, ok := findBYOKProvider(id)
	if !qualified || !ok || !byokModelName.MatchString(model) {
		return BYOKProvider{}, "", "", ErrBYOKModelUnavailable
	}
	var encrypted, encoded string
	err := s.db.QueryRowContext(ctx, `SELECT encrypted_key, models FROM byok_credentials
		WHERE user_id=$1 AND provider=$2`, userID, id).Scan(&encrypted, &encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return BYOKProvider{}, "", "", ErrBYOKModelUnavailable
	}
	if err != nil {
		return BYOKProvider{}, "", "", err
	}
	var models []string
	if err := json.Unmarshal([]byte(encoded), &models); err != nil {
		return BYOKProvider{}, "", "", err
	}
	if !slices.Contains(models, model) {
		return BYOKProvider{}, "", "", ErrBYOKModelUnavailable
	}
	plaintext, err := s.secrets.Decrypt(encrypted)
	if err != nil {
		return BYOKProvider{}, "", "", err
	}
	key, valid := strings.CutPrefix(plaintext, byokCredentialScope(userID, id))
	if !valid || key == "" {
		return BYOKProvider{}, "", "", errors.New("invalid BYOK credential scope")
	}
	return provider, model, key, nil
}

func (s *BYOKService) RecordUsage(ctx context.Context, userID int64, day time.Time, provider, model string, u BYOKUsage) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO byok_daily_usage
		(user_id, day, provider, model, requests, metered_requests, input_tokens, output_tokens, cache_read_tokens, cache_reported_input_tokens)
		VALUES ($1,$2,$3,$4,1,$5,$6,$7,$8,$9) ON CONFLICT (user_id,day,provider,model) DO UPDATE SET
		requests=byok_daily_usage.requests+1,
		metered_requests=byok_daily_usage.metered_requests+EXCLUDED.metered_requests,
		input_tokens=byok_daily_usage.input_tokens+EXCLUDED.input_tokens,
		output_tokens=byok_daily_usage.output_tokens+EXCLUDED.output_tokens,
		cache_read_tokens=byok_daily_usage.cache_read_tokens+EXCLUDED.cache_read_tokens,
		cache_reported_input_tokens=byok_daily_usage.cache_reported_input_tokens+EXCLUDED.cache_reported_input_tokens`,
		userID, day.UTC().Format(time.DateOnly), provider, model, u.MeteredRequests, u.Input, u.Output, u.Cached, u.CacheReportedInput)
	return err
}

func (s *BYOKService) RecentUsage(ctx context.Context, userID int64) (BYOKUsage, error) {
	var u BYOKUsage
	firstDay := time.Now().UTC().AddDate(0, 0, -29).Format(time.DateOnly)
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(requests),0), COALESCE(SUM(metered_requests),0),
		COALESCE(SUM(input_tokens),0), COALESCE(SUM(output_tokens),0), COALESCE(SUM(cache_read_tokens),0), COALESCE(SUM(cache_reported_input_tokens),0)
		FROM byok_daily_usage WHERE user_id=$1 AND day >= $2`, userID, firstDay).
		Scan(&u.Requests, &u.MeteredRequests, &u.Input, &u.Output, &u.Cached, &u.CacheReportedInput)
	return u, err
}
