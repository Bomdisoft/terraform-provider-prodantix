// Package provider is the Prodantix OpenTofu provider: feature flags as
// resources over the Prodantix REST API, with a member's access token.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Flag is a flag's rule as the REST API reads and writes it.
type Flag struct {
	Key               string          `json:"key"`
	Description       string          `json:"description,omitempty"`
	Enabled           bool            `json:"enabled"`
	Type              string          `json:"type,omitempty"`
	Intent            string          `json:"intent,omitempty"`
	RolloutPercentage int64           `json:"rolloutPercentage"`
	Targeting         json.RawMessage `json:"targeting,omitempty"`
	Variations        json.RawMessage `json:"variations,omitempty"`
}

// Client calls the Prodantix REST API for one project.
type Client struct {
	Host    string
	Token   string
	Project string
	HTTP    *http.Client
}

// APIError is a refusal from the API, with its status and message.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("prodantix: %d: %s", e.Status, e.Message) }

// NotFound reports whether the API answered that the flag does not exist.
func NotFound(err error) bool {
	apiErr, ok := err.(*APIError)
	return ok && apiErr.Status == http.StatusNotFound
}

func (c *Client) url(path string) string {
	return strings.TrimRight(c.Host, "/") + "/v1/projects/" + url.PathEscape(c.Project) + path
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url(path), reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var refusal struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &refusal)
		message := refusal.Error.Message
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return &APIError{Status: resp.StatusCode, Message: message}
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

// Get reads one flag.
func (c *Client) Get(ctx context.Context, key string) (*Flag, error) {
	var flag Flag
	if err := c.do(ctx, http.MethodGet, "/flags/"+url.PathEscape(key), nil, &flag); err != nil {
		return nil, err
	}
	return &flag, nil
}

// Put creates or updates a flag.
func (c *Client) Put(ctx context.Context, flag Flag) (*Flag, error) {
	var written Flag
	if err := c.do(ctx, http.MethodPut, "/flags/"+url.PathEscape(flag.Key), flag, &written); err != nil {
		return nil, err
	}
	return &written, nil
}

// Archive archives a flag; archiving is how a flag leaves a project.
func (c *Client) Archive(ctx context.Context, key string) error {
	return c.do(ctx, http.MethodPost, "/flags/"+url.PathEscape(key)+"/archive", nil, nil)
}

// List reads every active flag, page by page.
func (c *Client) List(ctx context.Context) ([]Flag, error) {
	const page = 100
	var flags []Flag
	for {
		path := fmt.Sprintf("/flags?limit=%d", page)
		if n := len(flags); n > 0 {
			path += "&after=" + url.QueryEscape(flags[n-1].Key)
		}
		var batch []Flag
		if err := c.do(ctx, http.MethodGet, path, nil, &batch); err != nil {
			return nil, err
		}
		flags = append(flags, batch...)
		if len(batch) < page {
			return flags, nil
		}
	}
}
