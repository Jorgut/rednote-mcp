package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Feature struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type Capabilities struct {
	AsOf     string    `json:"as_of"`
	Features []Feature `json:"features"`
}

type PlanInput struct {
	Topic     string   `json:"topic" jsonschema:"Working title or topic supplied by the caller"`
	Audience  string   `json:"audience,omitempty" jsonschema:"Intended audience"`
	Goal      string   `json:"goal,omitempty" jsonschema:"What the note should help the audience understand or do"`
	KeyPoints []string `json:"key_points,omitempty" jsonschema:"Facts or ideas supplied by the caller"`
}

type PlanOutput struct {
	Topic          string   `json:"topic"`
	Audience       string   `json:"audience,omitempty"`
	Goal           string   `json:"goal,omitempty"`
	Outline        []string `json:"outline"`
	DraftChecklist []string `json:"draft_checklist"`
	SourceBoundary string   `json:"source_boundary"`
	Publishing     string   `json:"publishing"`
}

func getCapabilities(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, Capabilities, error) {
	capabilities := Capabilities{
		AsOf: "2026-12-02",
		Features: []Feature{
			{Name: "policy_source_check", Status: "available", Reason: "Fetches fixed official sources on demand and returns timestamps, status and response hashes for human review."},
			{Name: "local_draft_saving", Status: "available", Reason: "Saves new JSON drafts when REDNOTE_DRAFT_DIR is configured; existing files are never overwritten."},
			{Name: "local_note_planning", Status: "available", Reason: "Organizes caller-provided topics and key points without accessing an account."},
			{Name: "local_draft_preparation", Status: "available", Reason: "Returns caller-provided draft content and material references as a structured draft package."},
			{Name: "official_oauth_and_basic_profile", Status: "implemented_requires_configuration", Reason: "Official device authorization and basic profile tools require the operator's approved application credentials. Live account integration is not yet verified."},
			{Name: "read_notes_and_search", Status: "planned", Reason: "The official read_notes scope is not currently available."},
			{Name: "publish_notes", Status: "planned", Reason: "The official write_notes scope is not currently available and requires additional review."},
			{Name: "comments_likes_favorites_and_following", Status: "planned", Reason: "No approved official API capability has been verified for these actions."},
			{Name: "browser_automation_or_private_endpoints", Status: "disabled", Reason: "Policy authorization and account risk have not been established."},
			{Name: "policy_monitoring", Status: "planned", Reason: "Official sources have been identified; automated scheduled checks are not configured."},
		},
	}
	return nil, capabilities, nil
}

func planNote(_ context.Context, _ *mcp.CallToolRequest, input PlanInput) (*mcp.CallToolResult, PlanOutput, error) {
	if strings.TrimSpace(input.Topic) == "" {
		return nil, PlanOutput{}, fmt.Errorf("topic is required")
	}
	outline := []string{"开头：用一句话说明主题和读者能获得什么"}
	for _, point := range input.KeyPoints {
		if point = strings.TrimSpace(point); point != "" {
			outline = append(outline, "核心内容："+point)
		}
	}
	outline = append(outline, "结尾：总结要点，并提出一个自然的互动问题")
	return nil, PlanOutput{
		Topic: input.Topic, Audience: input.Audience, Goal: input.Goal,
		Outline:        outline,
		DraftChecklist: []string{"核对事实、数据、引用和素材授权", "检查标题与正文一致，避免夸大或无法证实的承诺", "确认图片、视频、音乐及人物肖像的使用权"},
		SourceBoundary: "仅使用本次输入提供的要点；本工具不访问网页、账号或外部内容。",
		Publishing:     "仅生成本地规划；不登录、上传、排期或发布。",
	}, nil
}

func main() {
	account, err := newAccountClient()
	if err != nil {
		log.Fatal(err)
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "rednote", Version: "0.2.0"}, nil)
	registerAccountTools(server, account)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "rednote_check_policy_sources",
		Description: "Fetch two fixed official policy pages on demand and report HTTP status and raw response hashes. Requires network access; does not interpret policy, grant permissions, save snapshots or configure scheduled monitoring.",
	}, checkPolicy)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "rednote_save_draft",
		Description: "Save a new local JSON draft under the configured REDNOTE_DRAFT_DIR. Creates a unique file and returns its path. Does not upload or publish.",
	}, saveDraft)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "rednote_capabilities",
		Description: "Show Rednote implementation states, configuration requirements and dated policy gates. Does not itself access an account.",
	}, getCapabilities)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "rednote_prepare_draft",
		Description: "Package caller-provided title, body and material references for manual review. References are not opened or uploaded. Returns content without saving files or publishing.",
	}, prepareDraft)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "rednote_plan_note",
		Description: "Create a local note outline and review checklist from caller-provided material. Does not access external sites or accounts and cannot upload or publish.",
	}, planNote)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
