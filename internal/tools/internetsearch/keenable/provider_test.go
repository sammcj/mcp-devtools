package keenable

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
)

type clientFunc func(*http.Request) (*http.Response, error)

func (f clientFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

func testProvider(t *testing.T, status int, body string, check func(*http.Request)) *Provider {
	t.Helper()
	t.Setenv("KEENABLE_API_KEY", "test-key")
	p := NewProvider()
	p.client = clientFunc(func(req *http.Request) (*http.Response, error) {
		if check != nil {
			check(req)
		}
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	return p
}

func testLogger() *logrus.Logger {
	l := logrus.New()
	l.SetOutput(io.Discard)
	return l
}

func TestKeenableConfiguration(t *testing.T) {
	t.Setenv("KEENABLE_API_KEY", "  ")
	if NewProvider() != nil {
		t.Fatal("expected Keenable to be disabled without a key")
	}
	t.Setenv("KEENABLE_API_KEY", "test-key")
	p := NewProvider()
	if p == nil || !p.IsAvailable() || p.GetName() != "keenable" {
		t.Fatal("expected Keenable to be available with a key")
	}
}

func TestKeenableSearch(t *testing.T) {
	want := map[string]any{"query": "golang", "max_results": float64(3), "site": "go.dev", "published_after": "7d"}
	p := testProvider(t, 200, "{\"results\":[{\"title\":\"Go\",\"url\":\"https://go.dev\",\"snippet\":\"text\",\"published_at\":\"2026-12-01\"},{\"title\":\"Other\",\"url\":\"https://example.com\",\"snippet\":\"more\",\"published_at\":null},{\"title\":\"No URL\"}]}", func(req *http.Request) {
		if req.Method != http.MethodPost || req.URL.String() != "https://api.keenable.ai/v1/search" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
		if req.Header.Get("X-API-Key") != "test-key" || req.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected headers")
		}
		var got map[string]any
		if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("request body = %#v, want %#v", got, want)
		}
	})
	resp, err := p.Search(context.Background(), testLogger(), "web", map[string]any{
		"query": "golang", "count": float64(3), "keenable_site": "go.dev", "keenable_published_after": "7d",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "keenable" || len(resp.Results) != 2 {
		t.Fatalf("unexpected response: %#v", resp)
	}
	if resp.Results[0].Description != "text" || resp.Results[0].Metadata["published"] != "2026-12-01" {
		t.Errorf("unexpected first result: %#v", resp.Results[0])
	}
	if resp.Results[1].Metadata != nil {
		t.Errorf("unexpected metadata: %#v", resp.Results[1].Metadata)
	}
}

func TestKeenableResponses(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		wantErr string
	}{
		{"empty", 200, "{\"results\":[]}", ""},
		{"missing results", 200, "{}", "no results array"},
		{"invalid json", 200, "nope", "failed to parse"},
		{"unauthorized", 401, "private details", "status 401"},
		{"rate limited", 429, "private details", "status 429"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testProvider(t, tc.status, tc.body, nil)
			resp, err := p.Search(context.Background(), testLogger(), "web", map[string]any{"query": "q"})
			if tc.wantErr == "" {
				if err != nil || resp == nil || resp.Results == nil || len(resp.Results) != 0 {
					t.Fatalf("expected empty results, got %#v, %v", resp, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
			if strings.Contains(err.Error(), "test-key") || strings.Contains(err.Error(), "private details") {
				t.Errorf("error exposes private data: %v", err)
			}
		})
	}
}

func TestKeenableInvalidArguments(t *testing.T) {
	p := testProvider(t, 200, "", func(*http.Request) { t.Error("unexpected request") })
	for _, args := range []map[string]any{
		{"query": " "},
		{"query": "q", "count": float64(0)},
		{"query": "q", "count": float64(51)},
		{"query": "q", "count": 1.5},
		{"query": "q", "keenable_site": 3},
	} {
		if _, err := p.Search(context.Background(), testLogger(), "web", args); err == nil {
			t.Errorf("expected error for %#v", args)
		}
	}
	if _, err := p.Search(context.Background(), testLogger(), "images", map[string]any{"query": "q"}); err == nil {
		t.Error("expected error for unsupported search type")
	}
}

func TestKeenableTransportError(t *testing.T) {
	p := testProvider(t, 200, "", nil)
	p.client = clientFunc(func(*http.Request) (*http.Response, error) { return nil, context.Canceled })
	_, err := p.Search(context.Background(), testLogger(), "web", map[string]any{"query": "q"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want cancellation", err)
	}
}
