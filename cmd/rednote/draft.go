package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type DraftInput struct {
	Title     string   `json:"title" jsonschema:"Draft title supplied by the caller"`
	Body      string   `json:"body" jsonschema:"Draft body supplied by the caller"`
	Materials []string `json:"materials,omitempty" jsonschema:"Material references; not opened or verified"`
}

type SavedDraft struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

func saveDraft(ctx context.Context, req *mcp.CallToolRequest, in DraftInput) (*mcp.CallToolResult, SavedDraft, error) {
	_, draft, err := prepareDraft(ctx, req, in)
	if err != nil {
		return nil, SavedDraft{}, err
	}
	dir := strings.TrimSpace(os.Getenv("REDNOTE_DRAFT_DIR"))
	if dir == "" {
		return nil, SavedDraft{}, fmt.Errorf("set REDNOTE_DRAFT_DIR to enable local draft saving")
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return nil, SavedDraft{}, fmt.Errorf("resolve draft directory: %w", err)
	}
	data, err := json.MarshalIndent(draft, "", "  ")
	if err != nil {
		return nil, SavedDraft{}, fmt.Errorf("encode draft: %w", err)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, SavedDraft{}, fmt.Errorf("create draft directory: %w", err)
	}
	f, err := os.CreateTemp(dir, "draft-*.json")
	if err != nil {
		return nil, SavedDraft{}, fmt.Errorf("create draft: %w", err)
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, SavedDraft{}, fmt.Errorf("write draft: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return nil, SavedDraft{}, fmt.Errorf("close draft: %w", err)
	}
	return nil, SavedDraft{Path: f.Name(), Status: "saved_locally"}, nil
}

type DraftOutput struct {
	Title       string   `json:"title"`
	Body        string   `json:"body"`
	Materials   []string `json:"materials"`
	ReviewItems []string `json:"review_items"`
	Status      string   `json:"status"`
}

func prepareDraft(_ context.Context, _ *mcp.CallToolRequest, in DraftInput) (*mcp.CallToolResult, DraftOutput, error) {
	title, body := strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	if title == "" || body == "" {
		return nil, DraftOutput{}, fmt.Errorf("title and body must both contain text")
	}
	materials := make([]string, 0, len(in.Materials))
	for _, material := range in.Materials {
		if material = strings.TrimSpace(material); material != "" {
			materials = append(materials, material)
		}
	}
	return nil, DraftOutput{
		Title: title, Body: body, Materials: materials,
		ReviewItems: []string{"核对事实和引用", "确认素材授权与隐私", "在平台编辑器确认当前格式和字数要求"},
		Status:      "draft_only: content and material references have not been verified, saved, uploaded or published",
	}, nil
}
