//go:build unit

package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type byokTestTransport func(*http.Request) (*http.Response, error)

func (f byokTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type byokTestEncryptor struct{}

func (byokTestEncryptor) Encrypt(s string) (string, error) { return s, nil }
func (byokTestEncryptor) Decrypt(s string) (string, error) { return s, nil }

func TestBYOKChatRoutesOnlyToOwnersVendorAndMeasuresUsage(t *testing.T) {
	for _, test := range []struct {
		name           string
		userID         int64
		model          string
		vendor         string
		vendorModel    string
		upstreamURL    string
		stream         bool
		enabled        bool
		configured     bool
		upstreamStatus int
		wantStatus     int
	}{
		{name: "plain", userID: 20, model: "deepseek/deepseek-chat", vendor: "deepseek", vendorModel: "deepseek-chat", enabled: true, configured: true, upstreamStatus: 200, wantStatus: 200},
		{name: "another model same key", userID: 20, model: "qwen/qwen-plus", vendor: "qwen", vendorModel: "qwen-plus", stream: true, enabled: true, configured: true, upstreamStatus: 200, wantStatus: 200},
		{
			name: "Claude compatibility endpoint", userID: 20, model: "anthropic/claude-example",
			vendor: "anthropic", vendorModel: "claude-example", upstreamURL: "https://api.anthropic.com/v1/chat/completions",
			enabled: true, configured: true, upstreamStatus: 200, wantStatus: 200,
		},
		{
			name: "namespaced SiliconFlow model", userID: 20, model: "siliconflow/deepseek-ai/DeepSeek-V3",
			vendor: "siliconflow", vendorModel: "deepseek-ai/DeepSeek-V3", upstreamURL: "https://api.siliconflow.cn/v1/chat/completions",
			stream: true, enabled: true, configured: true, upstreamStatus: 200, wantStatus: 200,
		},
		{name: "private catalog", userID: 21, model: "deepseek/deepseek-chat", vendor: "deepseek", vendorModel: "deepseek-chat", enabled: true, wantStatus: 404},
		{name: "permission revoked", userID: 20, model: "deepseek/deepseek-chat", wantStatus: 403},
		{name: "vendor failure", userID: 20, model: "deepseek/deepseek-chat", vendor: "deepseek", vendorModel: "deepseek-chat", enabled: true, configured: true, upstreamStatus: 429, wantStatus: 429},
		{name: "vendor redirect blocked", userID: 20, model: "deepseek/deepseek-chat", vendor: "deepseek", vendorModel: "deepseek-chat", enabled: true, configured: true, upstreamStatus: 307, wantStatus: 502},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer db.Close()
			const keyID = int64(7)
			chat := NewBYOKHandler(service.NewBYOKService(db, byokTestEncryptor{}), &OpenAIGatewayHandler{
				concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(nil), SSEPingFormatComment, 0),
			})
			mock.ExpectQuery("SELECT EXISTS .*byok_api_keys").WithArgs(keyID, test.userID).
				WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(test.enabled))
			if test.enabled {
				rows := sqlmock.NewRows([]string{"encrypted_key", "models"})
				if test.configured {
					rows.AddRow("byok:20:"+test.vendor+":vendor-secret", `["`+test.vendorModel+`"]`)
				}
				mock.ExpectQuery("SELECT encrypted_key, models FROM byok_credentials").WithArgs(test.userID, test.vendor).WillReturnRows(rows)
			}
			if test.upstreamStatus == 200 {
				mock.ExpectExec("INSERT INTO byok_daily_usage").
					WithArgs(test.userID, time.Now().UTC().Format(time.DateOnly), test.vendor, test.vendorModel, 1, 10, 2, 3, 10).
					WillReturnResult(sqlmock.NewResult(0, 1))
			}
			var calls int
			chat.client.Transport = byokTestTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				require.Equal(t, 1, calls)
				require.Equal(t, "Bearer vendor-secret", r.Header.Get("Authorization"))
				require.Empty(t, r.Header.Get("Cookie"))
				require.Empty(t, r.Header.Get("X-Custom-Header"))
				require.Equal(t, "https", r.URL.Scheme)
				if test.upstreamURL != "" {
					require.Equal(t, test.upstreamURL, r.URL.String())
				}
				payload, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				require.Contains(t, string(payload), `"model":"`+test.vendorModel+`"`)
				body := `{"model":"` + test.vendorModel + `","usage":{"prompt_tokens":10,"completion_tokens":2,"prompt_cache_hit_tokens":3}}`
				header := make(http.Header)
				header.Set("Content-Type", "application/json")
				if test.stream {
					body = "data: " + body + "\n\ndata: [DONE]\n\n"
					header.Set("Content-Type", "text/event-stream")
				}
				if test.upstreamStatus != 200 {
					body = `{"error":{"message":"vendor-secret"}}`
				}
				if test.upstreamStatus == 307 {
					header.Set("Location", "https://example.test/leak")
				}
				return &http.Response{StatusCode: test.upstreamStatus, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			r := gin.New()
			r.POST("/byok/v1/chat/completions", func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), &service.APIKey{ID: keyID, UserID: test.userID})
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: test.userID})
			}, chat.ChatCompletions)
			stream := "false"
			if test.stream {
				stream = "true"
			}
			req := httptest.NewRequest(http.MethodPost, "/byok/v1/chat/completions", strings.NewReader(
				`{"model":"`+test.model+`","stream":`+stream+`}`))
			req.Header.Set("Authorization", "Bearer yuyi-key")
			req.Header.Set("Cookie", "browser-cookie")
			req.Header.Set("X-Custom-Header", "custom")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, test.wantStatus, rec.Code, rec.Body.String())
			require.NotContains(t, rec.Body.String(), "vendor-secret")
			if test.wantStatus == 200 {
				require.Contains(t, rec.Body.String(), `"model":"`+test.model+`"`)
			}
			if test.stream {
				require.Contains(t, rec.Body.String(), "data: [DONE]")
				require.True(t, rec.Flushed)
			}
			if test.configured {
				require.Equal(t, 1, calls)
			} else {
				require.Zero(t, calls)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
