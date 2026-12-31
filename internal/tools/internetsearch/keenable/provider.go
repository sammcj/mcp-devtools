// Package keenable implements an explicitly selected Keenable web search provider.
package keenable

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/sammcj/mcp-devtools/internal/security"
	"github.com/sammcj/mcp-devtools/internal/tools/internetsearch"
	"github.com/sirupsen/logrus"
)

const (
	searchURL       = "https://api.keenable.ai/v1/search"
	maxResponseSize = 10 << 20
)

// Provider searches the web with Keenable.
type Provider struct {
	apiKey   string
	endpoint string
	client   internetsearch.HTTPClientInterface
}

// NewProvider returns nil unless KEENABLE_API_KEY is set.
func NewProvider() *Provider {
	key := strings.TrimSpace(os.Getenv("KEENABLE_API_KEY"))
	if key == "" {
		return nil
	}
	return &Provider{
		apiKey:   key,
		endpoint: searchURL,
		client:   internetsearch.NewRateLimitedHTTPClient(),
	}
}

func (p *Provider) GetName() string             { return "keenable" }
func (p *Provider) GetSupportedTypes() []string { return []string{"web"} }
func (p *Provider) IsAvailable() bool {
	return p.client != nil && p.apiKey != "" && strings.TrimSpace(os.Getenv("KEENABLE_API_KEY")) != ""
}

func (p *Provider) Search(ctx context.Context, logger *logrus.Logger, searchType string, args map[string]any) (*internetsearch.SearchResponse, error) {
	if searchType != "web" {
		return nil, fmt.Errorf("unsupported search type for Keenable: %s", searchType)
	}
	body, err := buildRequest(args)
	if err != nil {
		return nil, err
	}

	reqURL, err := url.Parse(p.endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Keenable URL: %w", err)
	}
	if err := security.CheckDomainAccess(reqURL.Host); err != nil {
		if secErr, ok := err.(*security.SecurityError); ok {
			return nil, security.FormatSecurityBlockError(secErr)
		}
		return nil, err
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to encode Keenable request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create Keenable request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-API-Key", p.apiKey)
	req.Header.Set("User-Agent", "mcp-devtools/1.0")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("keenable request failed: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			logger.WithError(closeErr).Warn("Failed to close Keenable response body")
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("keenable API request failed with status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read Keenable response: %w", err)
	}
	if len(data) > maxResponseSize {
		return nil, fmt.Errorf("keenable response exceeds %d bytes", maxResponseSize)
	}

	if security.IsEnabled() {
		source := security.SourceContext{
			URL:         p.endpoint,
			Domain:      reqURL.Hostname(),
			ContentType: resp.Header.Get("Content-Type"),
			Tool:        "internetsearch",
		}
		if result, err := security.AnalyseContent(string(data), source); err == nil {
			switch result.Action {
			case security.ActionBlock:
				return nil, security.FormatSecurityBlockErrorFromResult(result)
			case security.ActionWarn:
				logger.WithField("security_id", result.ID).Warn(result.Message)
			}
		}
	}
	return parseResponse(data)
}

func buildRequest(args map[string]any) (map[string]any, error) {
	query, _ := args["query"].(string)
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("query is required for Keenable search")
	}
	count := 10
	if raw, ok := args["count"]; ok && raw != nil {
		n, valid := raw.(float64)
		if !valid || math.IsNaN(n) || n < 1 || n > 50 || n != math.Trunc(n) {
			return nil, fmt.Errorf("count must be an integer between 1 and 50 for Keenable search")
		}
		count = int(n)
	}
	body := map[string]any{"query": query, "max_results": count}
	for param, field := range map[string]string{
		"keenable_site":            "site",
		"keenable_published_after": "published_after",
	} {
		if raw, ok := args[param]; ok && raw != nil {
			value, valid := raw.(string)
			if !valid {
				return nil, fmt.Errorf("%s must be a string", param)
			}
			if value = strings.TrimSpace(value); value != "" {
				body[field] = value
			}
		}
	}
	return body, nil
}

func parseResponse(data []byte) (*internetsearch.SearchResponse, error) {
	var parsed struct {
		Results []struct {
			Title       string `json:"title"`
			URL         string `json:"url"`
			Snippet     string `json:"snippet"`
			PublishedAt string `json:"published_at"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse Keenable response: %w", err)
	}
	if parsed.Results == nil {
		return nil, fmt.Errorf("keenable response has no results array")
	}
	results := make([]internetsearch.SearchResult, 0, len(parsed.Results))
	for _, item := range parsed.Results {
		if item.URL == "" {
			continue
		}
		result := internetsearch.SearchResult{Title: item.Title, URL: item.URL, Description: item.Snippet}
		if item.PublishedAt != "" {
			result.Metadata = map[string]any{"published": item.PublishedAt}
		}
		results = append(results, result)
	}
	return &internetsearch.SearchResponse{Results: results, Provider: "keenable", Timestamp: time.Now()}, nil
}
