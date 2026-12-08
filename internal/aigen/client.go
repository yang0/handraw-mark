package aigen

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "http://127.0.0.1:3425/v1"
	DefaultAPIKey  = "magpie"
	DefaultModel   = "gpt-image-2.6"
	DefaultSize    = "1024x1024"
)

type Config struct {
	BaseURL     string `json:"baseUrl"`
	APIKey      string `json:"apiKey"`
	Model       string `json:"model"`
	DefaultSize string `json:"defaultSize,omitempty"`
	StyleSuffix string `json:"styleSuffix,omitempty"`
	TimeoutSec  int    `json:"timeoutSec,omitempty"`
}

func DefaultConfig() Config {
	cfg := Config{
		BaseURL:     strings.TrimRight(os.Getenv("HANDRAW_MARK_IMAGE_API"), "/"),
		APIKey:      strings.TrimSpace(os.Getenv("HANDRAW_MARK_IMAGE_KEY")),
		Model:       strings.TrimSpace(os.Getenv("HANDRAW_MARK_IMAGE_MODEL")),
		DefaultSize: DefaultSize,
		TimeoutSec:  120,
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	if cfg.APIKey == "" {
		cfg.APIKey = DefaultAPIKey
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	return cfg
}

// Normalize fills empty fields with defaults and trims accidental endpoint suffixes.
func (c Config) Normalize() Config {
	def := DefaultConfig()
	c.BaseURL = strings.TrimSpace(c.BaseURL)
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	if strings.HasSuffix(strings.ToLower(c.BaseURL), "/images/generations") {
		c.BaseURL = c.BaseURL[:len(c.BaseURL)-len("/images/generations")]
	}
	if c.BaseURL == "" {
		c.BaseURL = def.BaseURL
	}
	c.APIKey = strings.TrimSpace(c.APIKey)
	c.Model = strings.TrimSpace(c.Model)
	if c.Model == "" {
		c.Model = def.Model
	}
	c.DefaultSize = strings.TrimSpace(c.DefaultSize)
	if c.DefaultSize == "" {
		c.DefaultSize = DefaultSize
	}
	c.StyleSuffix = strings.TrimSpace(c.StyleSuffix)
	if c.TimeoutSec <= 0 {
		c.TimeoutSec = 120
	}
	if c.TimeoutSec > 600 {
		c.TimeoutSec = 600
	}
	return c
}

type TestResult struct {
	OK        bool     `json:"ok"`
	Status    int      `json:"status"`
	LatencyMs int64    `json:"latencyMs"`
	Models    []string `json:"models,omitempty"`
	Message   string   `json:"message"`
}

// TestConnection probes the configured OpenAI-compatible endpoint (/models) to verify reachability and auth.
func TestConnection(ctx context.Context, cfg Config) TestResult {
	cfg = cfg.Normalize()
	start := time.Now()
	timeout := 12 * time.Second
	client := &http.Client{Timeout: timeout}

	endpoint := cfg.BaseURL + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return TestResult{OK: false, Message: "接口地址格式无效：" + err.Error()}
	}
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := client.Do(req)
	if err != nil {
		return TestResult{
			OK:        false,
			LatencyMs: time.Since(start).Milliseconds(),
			Message:   "连接失败：" + err.Error(),
		}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	latency := time.Since(start).Milliseconds()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return TestResult{
			OK:        false,
			Status:    resp.StatusCode,
			LatencyMs: latency,
			Message:   fmt.Sprintf("鉴权失败 (HTTP %d)，请检查 API Key", resp.StatusCode),
		}
	}

	var models []string
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		for _, m := range parsed.Data {
			if strings.TrimSpace(m.ID) != "" {
				models = append(models, m.ID)
			}
		}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		msg := fmt.Sprintf("连接成功 (%dms)", latency)
		if len(models) > 0 {
			msg = fmt.Sprintf("连接成功 (%dms)，发现 %d 个可用模型", latency, len(models))
		}
		return TestResult{OK: true, Status: resp.StatusCode, LatencyMs: latency, Models: models, Message: msg}
	}
	// Some local gateways don't implement GET /models (404/405) even though POST /images/generations works.
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusMethodNotAllowed {
		return TestResult{
			OK:        true,
			Status:    resp.StatusCode,
			LatencyMs: latency,
			Message:   fmt.Sprintf("服务可达 (%dms，网关未开放 /models 列表，可直接测试生图)", latency),
		}
	}
	return TestResult{
		OK:        false,
		Status:    resp.StatusCode,
		LatencyMs: latency,
		Message:   fmt.Sprintf("接口返回异常 HTTP %d：%s", resp.StatusCode, truncateString(strings.TrimSpace(string(body)), 160)),
	}
}

func truncateString(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}

// GenerateImage calls the OpenAI-compatible /images/generations endpoint.
func GenerateImage(ctx context.Context, cfg Config, prompt, size string) ([]byte, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return nil, errors.New("prompt is required")
	}
	cfg = cfg.Normalize()
	if strings.TrimSpace(size) == "" {
		size = cfg.DefaultSize
	}
	if size == "" {
		size = DefaultSize
	}

	raw, status, respBody, err := callImagesAPI(ctx, cfg, prompt, size, true)
	if err != nil && status == http.StatusBadRequest && strings.Contains(strings.ToLower(string(respBody)), "response_format") {
		// Some OpenAI-compatible models (e.g. gpt-image-1 on certain relays) reject response_format.
		raw, _, _, err = callImagesAPI(ctx, cfg, prompt, size, false)
	}
	return raw, err
}

func callImagesAPI(ctx context.Context, cfg Config, prompt, size string, includeRespFormat bool) ([]byte, int, []byte, error) {
	payload := map[string]any{
		"model":  cfg.Model,
		"prompt": prompt,
		"n":      1,
		"size":   size,
	}
	if includeRespFormat {
		payload["response_format"] = "b64_json"
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+"/images/generations", bytes.NewReader(body))
	if err != nil {
		return nil, 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	timeout := time.Duration(cfg.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp.StatusCode, respBody, fmt.Errorf("image api HTTP %d: %s", resp.StatusCode, truncateString(strings.TrimSpace(string(respBody)), 260))
	}

	var parsed struct {
		Data []struct {
			B64JSON string `json:"b64_json"`
			URL     string `json:"url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, resp.StatusCode, respBody, fmt.Errorf("parse image api response: %w", err)
	}
	if len(parsed.Data) == 0 {
		return nil, resp.StatusCode, respBody, errors.New("image api returned empty data")
	}
	if parsed.Data[0].B64JSON != "" {
		raw, err := base64.StdEncoding.DecodeString(parsed.Data[0].B64JSON)
		return raw, resp.StatusCode, respBody, err
	}
	if parsed.Data[0].URL != "" {
		imgReq, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.Data[0].URL, nil)
		if err != nil {
			return nil, resp.StatusCode, respBody, err
		}
		imgResp, err := client.Do(imgReq)
		if err != nil {
			return nil, resp.StatusCode, respBody, err
		}
		defer imgResp.Body.Close()
		raw, err := io.ReadAll(imgResp.Body)
		return raw, imgResp.StatusCode, respBody, err
	}
	return nil, resp.StatusCode, respBody, errors.New("image api returned neither b64_json nor url")
}
