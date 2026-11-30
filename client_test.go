package hypixel

import (
	"net/http"
	"net/url"
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Parallel()

	client := NewClient("test-api-key")

	if client.APIKey != "test-api-key" {
		t.Errorf("Expected API key %s, got %s", "test-api-key", client.APIKey)
	}

	if client.RateLimit == nil {
		t.Error("rate limit not set")
	}
}

func TestClient_Get_URLBuilding(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		baseURL  string
		path     string
		query    url.Values
		expected string
	}{
		{
			name:     "default baseURL",
			path:     "skyblock/auctions",
			expected: "https://api.hypixel.net/v2/skyblock/auctions",
		},
		{
			name:     "baseURL with trailing slash",
			baseURL:  "https://api.hypixel.net/v2/",
			path:     "skyblock/auctions",
			expected: "https://api.hypixel.net/v2/skyblock/auctions",
		},
		{
			name:     "baseURL without trailing slash",
			baseURL:  "https://api.hypixel.net/v2",
			path:     "skyblock/auctions",
			expected: "https://api.hypixel.net/v2/skyblock/auctions",
		},
		{
			name:     "empty path",
			baseURL:  "https://api.hypixel.net/v2/",
			path:     "",
			expected: "https://api.hypixel.net/v2",
		},
		{
			name:     "path with leading slash",
			baseURL:  "https://api.hypixel.net/v2/",
			path:     "/skyblock/auctions",
			expected: "https://api.hypixel.net/v2/skyblock/auctions",
		},
		{
			name:     "query skips empty values",
			baseURL:  "https://example.com/v1",
			path:     "guild",
			query:    url.Values{"id": {""}, "name": {"value2"}},
			expected: "https://example.com/v1/guild?name=value2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var gotURL string

			client := &Client{
				BaseURL: tt.baseURL,
				PreRequestHook: func(req *http.Request) (Response, error) {
					gotURL = req.URL.String()

					return Response{Status: http.StatusOK}, nil
				},
			}

			if _, err := client.Get(t.Context(), Request{Path: tt.path, Query: tt.query}); err != nil {
				t.Fatalf("Get() returned unexpected error: %v", err)
			}

			if gotURL != tt.expected {
				t.Errorf("Get() built URL = %v, want %v", gotURL, tt.expected)
			}
		})
	}
}

func TestClient_Authentication(t *testing.T) {
	t.Parallel()

	var h http.Header

	c := &Client{
		APIKey: "test1",
		PreRequestHook: func(req *http.Request) (Response, error) {
			h = req.Header

			return Response{Status: http.StatusOK}, nil
		},
	}

	if _, err := c.Get(t.Context(), Request{Header: http.Header{"Head": {"value1"}}, Auth: true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if h.Get("Api-Key") != "test1" {
		t.Errorf("expected 'test1', got %s", h.Get("Api-Key"))
	}

	if h.Get("Head") != "value1" {
		t.Errorf("expected 'value1', got %s", h.Get("Head"))
	}
}

type sampleData struct {
	Success bool   `json:"success"`
	Name    string `json:"name"`
	Count   int    `json:"count"`
}

func TestResponse_Decode(t *testing.T) {
	t.Parallel()

	resp := Response{
		Status:  http.StatusOK,
		Content: []byte(`{"success":true,"name":"Hypixel","count":42}`),
	}

	data, err := resp.Decode[sampleData]()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !data.Success || data.Name != "Hypixel" || data.Count != 42 {
		t.Errorf("unexpected decoded data: %+v", data)
	}

	badResp := Response{
		Status:  http.StatusOK,
		Content: []byte(`{invalid json`),
	}
	if _, err := badResp.Decode[sampleData](); err == nil {
		t.Error("expected error for invalid json, got nil")
	}
}
