package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type PolicySource struct {
	URL        string `json:"url"`
	HTTPStatus int    `json:"http_status"`
	SHA256     string `json:"sha256,omitempty"`
	Error      string `json:"error,omitempty"`
}

type PolicyCheck struct {
	CheckedAt string         `json:"checked_at"`
	Sources   []PolicySource `json:"sources"`
	Notice    string         `json:"notice"`
}

func checkPolicy(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, PolicyCheck, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
		// Only contact the fixed official URLs; redirects are reported for review.
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	result := PolicyCheck{
		CheckedAt: time.Now().UTC().Format(time.RFC3339),
		Sources:   make([]PolicySource, 0, 2),
		Notice:    "Raw response hashes are for comparison only. They do not establish permissions or interpret policy. Dynamic pages may change without a policy update. No scheduled monitoring is configured.",
	}
	for _, url := range []string{"https://openaccount.xiaohongshu.com/docs/scope", "https://openaccount.xiaohongshu.com/docs/api-reference"} {
		if err := ctx.Err(); err != nil {
			return nil, PolicyCheck{}, err
		}
		source := PolicySource{URL: url}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, PolicyCheck{}, fmt.Errorf("create policy request: %w", err)
		}
		resp, err := client.Do(req)
		if err != nil {
			source.Error = err.Error()
		} else {
			source.HTTPStatus = resp.StatusCode
			const maxBytes = 2 << 20
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
			closeErr := resp.Body.Close()
			switch {
			case readErr != nil:
				source.Error = readErr.Error()
			case closeErr != nil:
				source.Error = closeErr.Error()
			case len(body) > maxBytes:
				source.Error = "response exceeds 2 MiB limit"
			case resp.StatusCode != http.StatusOK:
				source.Error = fmt.Sprintf("unexpected HTTP status %d", resp.StatusCode)
			case len(body) == 0:
				source.Error = "empty response"
			default:
				source.SHA256 = fmt.Sprintf("%x", sha256.Sum256(body))
			}
		}
		result.Sources = append(result.Sources, source)
	}
	return nil, result, nil
}
