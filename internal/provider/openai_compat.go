package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/buildytech/server/internal/secrets"
)

const (
	defaultUpstreamTimeout = 30 * time.Second
	maxUpstreamBodyBytes   = 8 << 20 // 8 MiB
)

var imageModelRe = regexp.MustCompile("(?i)imagine|image")

// OpenAICompatOptions configures an OpenAI-compatible HTTP provider client.
type OpenAICompatOptions struct {
	Name         string
	BaseURL      string
	SecretName   string
	DefaultModel string
	Headers      map[string]string
	Timeout      time.Duration
	HTTPClient   *http.Client
}

// Option mutates OpenAICompatOptions during provider construction.
type Option func(*OpenAICompatOptions)

// WithBaseURL overrides the provider's base URL (useful for gateways and tests).
func WithBaseURL(baseURL string) Option {
	return func(o *OpenAICompatOptions) { o.BaseURL = strings.TrimRight(baseURL, "/") }
}

// WithDefaultModel overrides the provider's default model ID.
func WithDefaultModel(model string) Option {
	return func(o *OpenAICompatOptions) { o.DefaultModel = model }
}

// WithTimeout overrides the HTTP client timeout.
func WithTimeout(d time.Duration) Option {
	return func(o *OpenAICompatOptions) { o.Timeout = d }
}

// WithHTTPClient injects a custom *http.Client.
func WithHTTPClient(c *http.Client) Option {
	return func(o *OpenAICompatOptions) { o.HTTPClient = c }
}

// OpenAICompatClient implements Client against any OpenAI-compatible HTTP API.
// Secrets are fetched on demand from SecretProvider and never stored or echoed.
type OpenAICompatClient struct {
	name         string
	baseURL      string
	secretName   string
	defaultModel string
	headers      map[string]string
	secrets      secrets.SecretProvider
	httpClient   *http.Client
}

// NewOpenAICompatClient builds a reusable OpenAI-compatible provider client.
func NewOpenAICompatClient(sec secrets.SecretProvider, opts OpenAICompatOptions) *OpenAICompatClient {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultUpstreamTimeout
	}
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: timeout}
	}
	hdrs := make(map[string]string, len(opts.Headers))
	for k, v := range opts.Headers {
		hdrs[k] = v
	}
	return &OpenAICompatClient{
		name:         opts.Name,
		baseURL:      strings.TrimRight(opts.BaseURL, "/"),
		secretName:   opts.SecretName,
		defaultModel: opts.DefaultModel,
		headers:      hdrs,
		secrets:      sec,
		httpClient:   hc,
	}
}

// NewXAIProvider creates the xAI provider backed by XAI_API_KEY.
func NewXAIProvider(sec secrets.SecretProvider, opts ...Option) *OpenAICompatClient {
	cfg := OpenAICompatOptions{
		Name:         "xai",
		BaseURL:      "https://api.x.ai/v1",
		SecretName:   "XAI_API_KEY",
		DefaultModel: "grok-4.20-0309-non-reasoning",
		Timeout:      defaultUpstreamTimeout,
	}
	for _, fn := range opts {
		fn(&cfg)
	}
	return NewOpenAICompatClient(sec, cfg)
}

// NewOpenRouterProvider creates the OpenRouter provider backed by OPENROUTER_API_KEY.
func NewOpenRouterProvider(sec secrets.SecretProvider, opts ...Option) *OpenAICompatClient {
	cfg := OpenAICompatOptions{
		Name:         "openrouter",
		BaseURL:      "https://openrouter.ai/api/v1",
		SecretName:   "OPENROUTER_API_KEY",
		DefaultModel: "x-ai/grok-4",
		Headers: map[string]string{
			"X-Title": "BuildY Server",
		},
		Timeout: defaultUpstreamTimeout,
	}
	for _, fn := range opts {
		fn(&cfg)
	}
	return NewOpenAICompatClient(sec, cfg)
}

func (c *OpenAICompatClient) Name() string {
	return c.name
}

func (c *OpenAICompatClient) DefaultModel() string {
	return c.defaultModel
}

func (c *OpenAICompatClient) apiKey(ctx context.Context) (string, error) {
	if c.secrets == nil {
		return "", ErrNotConfigured
	}
	key, err := c.secrets.Get(ctx, c.secretName)
	if err != nil || strings.TrimSpace(key) == "" {
		return "", ErrNotConfigured
	}
	return strings.TrimSpace(key), nil
}

func (c *OpenAICompatClient) Configured(ctx context.Context) bool {
	_, err := c.apiKey(ctx)
	return err == nil
}

func (c *OpenAICompatClient) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	key, err := c.apiKey(ctx)
	if err != nil {
		return nil, err
	}
	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = c.defaultModel
	}
	if len(req.Messages) == 0 {
		return nil, errors.New("completion request requires at least one message")
	}

	wireReq := map[string]any{
		"model":    model,
		"messages": req.Messages,
	}
	if req.Temperature != nil {
		wireReq["temperature"] = *req.Temperature
	}
	if req.MaxTokens > 0 {
		wireReq["max_tokens"] = req.MaxTokens
	}
	bodyBytes, err := json.Marshal(wireReq)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, scrubError(err, key)
	}
	c.applyHeaders(httpReq, key)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, scrubError(err, key)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBodyBytes))
	if err != nil {
		return nil, scrubError(err, key)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := scrubString(strings.TrimSpace(string(raw)), key)
		if len(snippet) > 240 {
			snippet = snippet[:240]
		}
		return nil, fmt.Errorf("%w (%s status %d): %s", ErrUpstreamFailure, c.name, resp.StatusCode, snippet)
	}

	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode %s completion response: %w", c.name, err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("%w (%s): empty choices", ErrUpstreamFailure, c.name)
	}
	usedModel := parsed.Model
	if usedModel == "" {
		usedModel = model
	}
	return &CompletionResponse{
		Provider: c.name,
		Model:    usedModel,
		Content:  parsed.Choices[0].Message.Content,
		Usage: Usage{
			PromptTokens:     parsed.Usage.PromptTokens,
			CompletionTokens: parsed.Usage.CompletionTokens,
			TotalTokens:      parsed.Usage.TotalTokens,
		},
	}, nil
}

func (c *OpenAICompatClient) ListModels(ctx context.Context) ([]ModelInfo, error) {
	key, err := c.apiKey(ctx)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/models", nil)
	if err != nil {
		return nil, scrubError(err, key)
	}
	c.applyHeaders(httpReq, key)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, scrubError(err, key)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBodyBytes))
	if err != nil {
		return nil, scrubError(err, key)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet := scrubString(strings.TrimSpace(string(raw)), key)
		if len(snippet) > 240 {
			snippet = snippet[:240]
		}
		return nil, fmt.Errorf("%w (%s models status %d): %s", ErrUpstreamFailure, c.name, resp.StatusCode, snippet)
	}

	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("decode %s models response: %w", c.name, err)
	}
	rows, _ := payload["data"].([]any)
	if len(rows) == 0 {
		rows, _ = payload["models"].([]any)
	}

	seen := make(map[string]bool, len(rows))
	models := make([]ModelInfo, 0, len(rows))
	for _, row := range rows {
		id := extractModelID(row)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		cat := "chat"
		if imageModelRe.MatchString(id) {
			cat = "image"
		}
		models = append(models, ModelInfo{
			ID:       id,
			Provider: c.name,
			Category: cat,
		})
	}
	sort.Slice(models, func(i, j int) bool {
		return models[i].ID < models[j].ID
	})
	return models, nil
}

func (c *OpenAICompatClient) applyHeaders(req *http.Request, key string) {
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Accept", "application/json")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
}

func extractModelID(row any) string {
	switch v := row.(type) {
	case string:
		return strings.TrimSpace(v)
	case map[string]any:
		if s, ok := v["id"].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
		if s, ok := v["name"].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func scrubString(s, secret string) string {
	if secret == "" {
		return s
	}
	return strings.ReplaceAll(s, secret, "[REDACTED]")
}

func scrubError(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}
	msg := err.Error()
	if !strings.Contains(msg, secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(msg, secret, "[REDACTED]"))
}
