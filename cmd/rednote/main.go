package main

import (
	"context"
	"log"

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

func getCapabilities(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, Capabilities, error) {
	capabilities := Capabilities{
		AsOf: "2026-10-30",
		Features: []Feature{
			{Name: "official_oauth_and_basic_profile", Status: "planned", Reason: "The official Open Platform documents basic_info OAuth, but this project has no registered application credentials yet."},
			{Name: "read_notes_and_search", Status: "planned", Reason: "The official read_notes scope is not currently available."},
			{Name: "publish_notes", Status: "planned", Reason: "The official write_notes scope is not currently available and requires additional review."},
			{Name: "comments_likes_favorites_and_following", Status: "planned", Reason: "No approved official API capability has been verified for these actions."},
			{Name: "browser_automation_or_private_endpoints", Status: "disabled", Reason: "Policy authorization and account risk have not been established."},
			{Name: "policy_monitoring", Status: "planned", Reason: "Official sources have been identified; automated scheduled checks are not configured."},
		},
	}
	return nil, capabilities, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "rednote", Version: "0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "rednote_capabilities",
		Description: "Show Rednote feature states and their current policy gates. This server does not log in to or operate a Xiaohongshu account.",
	}, getCapabilities)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
