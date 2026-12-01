package handler

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"go.uber.org/zap"
)

type BYOKHandler struct {
	service *service.BYOKService
	gateway *OpenAIGatewayHandler
	client  *http.Client
}

func NewBYOKHandler(byok *service.BYOKService, gateway *OpenAIGatewayHandler) *BYOKHandler {
	return &BYOKHandler{
		service: byok,
		gateway: gateway,
		client: &http.Client{
			Timeout: 10 * time.Minute,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (h *BYOKHandler) Settings(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Unauthorized")
		return
	}
	ctx := c.Request.Context()
	credentials, err := h.service.Credentials(ctx, subject.UserID)
	if err != nil {
		byokSettingsError(c, err)
		return
	}
	keys, err := h.service.EnabledKeys(ctx, subject.UserID)
	if err != nil {
		byokSettingsError(c, err)
		return
	}
	usage, err := h.service.RecentUsage(ctx, subject.UserID)
	if err != nil {
		byokSettingsError(c, err)
		return
	}
	response.Success(c, gin.H{
		"providers":       service.BYOKProviders(),
		"credentials":     credentials,
		"enabled_key_ids": keys,
		"usage":           usage,
	})
}

func (h *BYOKHandler) SaveCredential(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Unauthorized")
		return
	}
	var input struct {
		Key    string   `json:"api_key"`
		Models []string `json:"models"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil || json.Unmarshal(payload, &input) != nil {
		response.BadRequest(c, "Invalid BYOK configuration")
		return
	}
	byokSettingsError(c, h.service.SaveCredential(c.Request.Context(), subject.UserID, c.Param("provider"), input.Key, input.Models))
}

func (h *BYOKHandler) DeleteCredential(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Unauthorized")
		return
	}
	byokSettingsError(c, h.service.DeleteCredential(c.Request.Context(), subject.UserID, c.Param("provider")))
}

func (h *BYOKHandler) SetKey(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Unauthorized")
		return
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024)
	if err != nil || id <= 0 || c.ShouldBindJSON(&input) != nil || input.Enabled == nil {
		response.BadRequest(c, "Invalid key configuration")
		return
	}
	byokSettingsError(c, h.service.SetKeyEnabled(c.Request.Context(), subject.UserID, id, *input.Enabled))
}

func byokSettingsError(c *gin.Context, err error) {
	switch {
	case err == nil:
		response.Success(c, gin.H{"ok": true})
	case errors.Is(err, service.ErrBYOKInvalid):
		response.BadRequest(c, "Invalid provider, API key, or model list")
	case errors.Is(err, service.ErrBYOKKeyNotFound):
		response.NotFound(c, "API key not found")
	default:
		response.InternalError(c, "BYOK settings are temporarily unavailable")
	}
}

func (h *BYOKHandler) Models(c *gin.Context) {
	key, ok := h.authorize(c)
	if !ok {
		return
	}
	credentials, err := h.service.Credentials(c.Request.Context(), key.UserID)
	if err != nil {
		h.gateway.errorResponse(c, 503, "api_error", "BYOK model catalog is temporarily unavailable")
		return
	}
	data := make([]gin.H, 0)
	for _, credential := range credentials {
		for _, model := range credential.Models {
			data = append(data, gin.H{
				"id":       credential.Provider + "/" + model,
				"object":   "model",
				"owned_by": credential.Provider,
				"created":  0,
			})
		}
	}
	c.JSON(http.StatusOK, gin.H{"object": "list", "data": data})
}

func (h *BYOKHandler) authorize(c *gin.Context) (*service.APIKey, bool) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok {
		h.gateway.errorResponse(c, 401, "authentication_error", "Invalid API key")
		return nil, false
	}
	err := h.service.CheckKey(c.Request.Context(), key.UserID, key.ID)
	if errors.Is(err, service.ErrBYOKNotEnabled) {
		h.gateway.errorResponse(c, 403, "permission_error", "Enable BYOK for this YuYi API key first")
		return nil, false
	}
	if err != nil {
		h.gateway.errorResponse(c, 503, "api_error", "BYOK authorization is temporarily unavailable")
		return nil, false
	}
	return key, true
}

func (h *BYOKHandler) ChatCompletions(c *gin.Context) {
	key, ok := h.authorize(c)
	if !ok {
		return
	}
	log := requestLogger(c, "handler.byok", zap.Int64("user_id", key.UserID), zap.Int64("api_key_id", key.ID))
	body, err := httputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		if !handleRequestBodyReadError(c, log, err) {
			h.gateway.errorResponse(c, 400, "invalid_request_error", "Unable to read request body")
		}
		return
	}
	modelField := gjson.GetBytes(body, "model")
	stream, validStream := parseOpenAICompatibleStream(body)
	if !gjson.ValidBytes(body) || modelField.Type != gjson.String || modelField.String() == "" || !validStream {
		h.gateway.errorResponse(c, 400, "invalid_request_error", "A model and a valid stream option are required")
		return
	}
	requested := modelField.String()
	ctx := c.Request.Context()
	provider, model, vendorKey, err := h.service.Resolve(ctx, key.UserID, requested)
	if errors.Is(err, service.ErrBYOKModelUnavailable) {
		h.gateway.errorResponse(c, 404, "model_not_found", "This model is not configured in BYOK")
		return
	}
	if err != nil {
		h.gateway.errorResponse(c, 503, "api_error", "BYOK credentials are temporarily unavailable")
		return
	}
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	if decision := h.gateway.checkSecurityAudit(c, log, key, subject, service.ContentModerationProtocolOpenAIChat, requested, body); decision != nil && !decision.AllowNextStage {
		h.gateway.openAISecurityAuditError(c, decision)
		return
	}
	if h.gateway.rejectIfCyberSessionBlocked(c, key, body, requested, cyberBlockFormatChat) {
		return
	}
	if err := h.gateway.billingCacheService.CheckRequestRPM(ctx, key.User, key.Group); err != nil {
		status, code, message, retryAfter := billingErrorDetails(err)
		if retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		h.gateway.errorResponse(c, status, code, message)
		return
	}
	// A BYOK failure is returned before any platform dispatch or billing logic is entered.
	streamStarted := false
	release, acquired := h.gateway.acquireResponsesUserSlot(c, subject.UserID, subject.Concurrency, false, &streamStarted, log)
	if !acquired {
		return
	}
	if release != nil {
		defer release()
	}
	forwardBody, err := sjson.SetBytes(body, "model", model)
	if err != nil {
		h.gateway.errorResponse(c, 400, "invalid_request_error", "Cannot encode request model")
		return
	}
	h.forwardChat(c, log, key.UserID, provider, model, requested, vendorKey, forwardBody, stream)
}

func (h *BYOKHandler) forwardChat(c *gin.Context, log *zap.Logger, userID int64, provider service.BYOKProvider, model, requested, vendorKey string, body []byte, stream bool) {
	start := time.Now()
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, provider.ChatURL, bytes.NewReader(body))
	if err != nil {
		h.gateway.errorResponse(c, 502, "api_error", "Could not prepare vendor request")
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+vendorKey)
	resp, err := h.client.Do(req)
	if err != nil {
		if c.Request.Context().Err() == nil {
			h.gateway.errorResponse(c, 502, "api_error", "Could not reach BYOK vendor")
		}
		return
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		status := resp.StatusCode
		if status < 400 || status >= 500 {
			status = http.StatusBadGateway
		}
		if retry, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && retry > 0 {
			c.Header("Retry-After", strconv.Itoa(retry))
		}
		h.gateway.errorResponse(c, status, "upstream_error", "BYOK vendor rejected the request. Check the vendor key, model access and account limits.")
		return
	}

	var usage service.BYOKUsage
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 2*time.Second)
		defer cancel()
		if err := h.service.RecordUsage(ctx, userID, start, provider.ID, model, usage); err != nil {
			log.Warn("byok usage write failed")
		}
	}()
	if stream {
		mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		if mediaType != "text/event-stream" {
			h.gateway.errorResponse(c, 502, "upstream_error", "BYOK vendor did not return a stream")
			return
		}
		usage = writeBYOKStream(c, resp.Body, requested)
		return
	}
	const maxResponseBytes = 16 << 20
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(payload) > maxResponseBytes || !gjson.ValidBytes(payload) || gjson.GetBytes(payload, "error").Exists() {
		h.gateway.errorResponse(c, 502, "upstream_error", "Invalid BYOK vendor response")
		return
	}
	usage = byokReportedUsage(payload)
	c.Data(http.StatusOK, "application/json", byokResponseModel(payload, requested))
}

func byokResponseModel(payload []byte, requested string) []byte {
	if !gjson.GetBytes(payload, "model").Exists() {
		return payload
	}
	if updated, err := sjson.SetBytes(payload, "model", requested); err == nil {
		return updated
	}
	return payload
}

func byokReportedUsage(payload []byte) service.BYOKUsage {
	u := gjson.GetBytes(payload, "usage")
	if !u.IsObject() || u.Get("prompt_tokens").Type != gjson.Number || u.Get("completion_tokens").Type != gjson.Number {
		return service.BYOKUsage{}
	}
	// Bound vendor-supplied counters and avoid overstating cache hits.
	input := min(max(u.Get("prompt_tokens").Int(), 0), 1_000_000_000)
	output := min(max(u.Get("completion_tokens").Int(), 0), 1_000_000_000)
	usage := service.BYOKUsage{MeteredRequests: 1, Input: input, Output: output}
	cached := u.Get("prompt_tokens_details.cached_tokens")
	if cached.Type != gjson.Number {
		cached = u.Get("prompt_cache_hit_tokens")
	}
	if cached.Type == gjson.Number {
		usage.Cached = min(max(cached.Int(), 0), input)
		usage.CacheReportedInput = input
	}
	return usage
}

func writeBYOKStream(c *gin.Context, body io.Reader, requested string) service.BYOKUsage {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 16<<10), 2<<20)
	var usage service.BYOKUsage
	for scanner.Scan() {
		line := scanner.Text()
		if data, found := strings.CutPrefix(line, "data:"); found {
			payload := []byte(strings.TrimSpace(data))
			if gjson.GetBytes(payload, "error").Exists() {
				_, _ = io.WriteString(c.Writer, "data: {\"error\":{\"type\":\"upstream_error\",\"message\":\"BYOK vendor stream failed\"}}\n\n")
				c.Writer.Flush()
				return usage
			}
			if current := byokReportedUsage(payload); current.MeteredRequests > 0 {
				usage = current
			}
			line = "data: " + string(byokResponseModel(payload, requested))
		}
		if _, err := io.WriteString(c.Writer, line+"\n"); err != nil {
			break
		}
		if line == "" {
			c.Writer.Flush()
		}
	}
	return usage
}
