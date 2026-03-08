package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// APIClient is the base HTTP client for all EIS service calls
type APIClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewAPIClient creates an API client with the given base URL and transport
func NewAPIClient(baseURL string, transport http.RoundTripper) *APIClient {
	return &APIClient{
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   30 * time.Second,
		},
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// Get performs a GET request to the given path with query parameters
func (c *APIClient) Get(ctx context.Context, path string, query url.Values) (*http.Response, error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, ParseError(resp)
	}

	return resp, nil
}

// Post performs a POST request with a JSON body
func (c *APIClient) Post(ctx context.Context, path string, body any) (*http.Response, error) {
	return c.doJSON(ctx, "POST", path, body)
}

// Put performs a PUT request with a JSON body
func (c *APIClient) Put(ctx context.Context, path string, body any) (*http.Response, error) {
	return c.doJSON(ctx, "PUT", path, body)
}

// Patch performs a PATCH request with a JSON body
func (c *APIClient) Patch(ctx context.Context, path string, body any) (*http.Response, error) {
	return c.doJSON(ctx, "PATCH", path, body)
}

// Delete performs a DELETE request
func (c *APIClient) Delete(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "DELETE", c.baseURL+path, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, ParseError(resp)
	}

	return resp, nil
}

func (c *APIClient) doJSON(ctx context.Context, method, path string, body any) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		return nil, ParseError(resp)
	}

	return resp, nil
}

// DecodeJSON reads the response body into the target value
func DecodeJSON[T any](resp *http.Response) (T, error) {
	var result T
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("parsing response: %w", err)
	}
	return result, nil
}
