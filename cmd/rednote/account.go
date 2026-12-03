package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Account credentials never enter tool inputs, outputs, logs or draft files.
// A service restart discards the session. A distributed client must use its own approved app.
type accountClient struct {
	mu                  sync.Mutex
	http                *http.Client
	base, appID, secret string
	device              string
	expires, nextPoll   time.Time
	interval            time.Duration
	tokens              accountTokens
}

type accountTokens struct {
	Access         string   `json:"access_token"`
	Refresh        string   `json:"refresh_token"`
	Expires        int64    `json:"expire_time"`
	RefreshExpires int64    `json:"refresh_expire_time"`
	OpenID         string   `json:"open_id"`
	Scope          []string `json:"scope"`
}

type accountReply struct {
	Code    *int            `json:"code"`
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
}

type LoginPrompt struct {
	Status           string `json:"status"`
	VerificationURL  string `json:"verification_url"`
	UserCode         string `json:"user_code"`
	ExpiresIn        int    `json:"expires_in"`
	PollAfterSeconds int    `json:"poll_after_seconds"`
}

type AccountStatus struct {
	Configured       bool     `json:"configured"`
	Status           string   `json:"status"`
	OpenID           string   `json:"open_id,omitempty"`
	Scope            []string `json:"scope,omitempty"`
	PollAfterSeconds int      `json:"poll_after_seconds,omitempty"`
	Notice           string   `json:"notice,omitempty"`
}

type BasicProfile struct {
	OpenID   string `json:"open_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   int    `json:"gender"`
	Region   string `json:"region"`
}

func newAccountClient() (*accountClient, error) {
	base := "https://openaccount.xiaohongshu.com"
	switch os.Getenv("REDNOTE_ACCOUNT_ENV") {
	case "", "prod":
	case "beta":
		base = "https://openaccount.beta.xiaohongshu.com"
	default:
		return nil, fmt.Errorf("REDNOTE_ACCOUNT_ENV must be prod or beta")
	}
	return &accountClient{
		base: base, appID: strings.TrimSpace(os.Getenv("REDNOTE_APP_ID")), secret: strings.TrimSpace(os.Getenv("REDNOTE_APP_SECRET")),
		http: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (a *accountClient) configured() bool { return a.appID != "" && a.secret != "" }

func (a *accountClient) post(ctx context.Context, path string, payload any, bearer string) (accountReply, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return accountReply{}, fmt.Errorf("encode official request")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base+"/api/sns/v1/oauth2/"+path, bytes.NewReader(data))
	if err != nil {
		return accountReply{}, fmt.Errorf("create official request")
	}
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return accountReply{}, fmt.Errorf("official request failed; check network or cancellation")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return accountReply{}, fmt.Errorf("official API returned HTTP %d", resp.StatusCode)
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return accountReply{}, fmt.Errorf("official response unreadable or exceeds 1 MiB")
	}
	var reply accountReply
	if json.Unmarshal(body, &reply) != nil || reply.Code == nil {
		return accountReply{}, fmt.Errorf("invalid official API response")
	}
	return reply, nil
}

func successful(reply accountReply) error {
	if *reply.Code != 0 || !reply.Success {
		return fmt.Errorf("official API error code %d", *reply.Code)
	}
	return nil
}

func (a *accountClient) begin(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, LoginPrompt, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.configured() {
		return nil, LoginPrompt{}, fmt.Errorf("configure approved REDNOTE_APP_ID and REDNOTE_APP_SECRET in the server environment; do not send secrets in chat")
	}
	if a.device != "" && time.Now().Before(a.expires) {
		return nil, LoginPrompt{}, fmt.Errorf("a login is pending; poll it or clear the local session before starting again")
	}
	r, err := a.post(ctx, "device/code", map[string]any{"app_id": a.appID, "app_secret": a.secret, "scopes": []string{"basic_info"}, "client_name": "Rednote MCP", "scene": "web"}, "")
	if err != nil {
		return nil, LoginPrompt{}, err
	}
	if err = successful(r); err != nil {
		return nil, LoginPrompt{}, err
	}
	var data struct {
		Device   string `json:"device_code"`
		UserCode string `json:"user_code"`
		URL      string `json:"verification_uri_complete"`
		Expires  int    `json:"expires_in"`
		Interval int    `json:"interval"`
	}
	if json.Unmarshal(r.Data, &data) != nil || data.Device == "" || data.UserCode == "" || data.Expires <= 0 || data.Expires > 86400 || data.Interval < 1 || data.Interval > 3600 {
		return nil, LoginPrompt{}, fmt.Errorf("incomplete device authorization response")
	}
	u, err := url.Parse(data.URL)
	base, _ := url.Parse(a.base)
	if err != nil || u.Scheme != "https" || u.Host != base.Host || u.User != nil {
		return nil, LoginPrompt{}, fmt.Errorf("unexpected official verification URL")
	}
	a.device = data.Device
	a.expires = time.Now().Add(time.Duration(data.Expires) * time.Second)
	a.interval = time.Duration(data.Interval) * time.Second
	a.nextPoll = time.Now().Add(a.interval)
	return nil, LoginPrompt{Status: "authorization_pending", VerificationURL: data.URL, UserCode: data.UserCode, ExpiresIn: data.Expires, PollAfterSeconds: data.Interval}, nil
}

func (a *accountClient) state() AccountStatus {
	s := AccountStatus{Configured: a.configured(), Status: "signed_out", Notice: "Local memory only; restarting clears credentials. This is not SkillHub or mini-tool authorization."}
	if a.tokens.Access != "" {
		s.Status = "authorized"
		if time.Now().Unix() >= a.tokens.Expires {
			s.Status = "access_expired"
		}
		s.OpenID = a.tokens.OpenID
		s.Scope = a.tokens.Scope
	}
	if a.device != "" && time.Now().Before(a.expires) {
		s.Status = "authorization_pending"
		if remaining := time.Until(a.nextPoll); remaining > 0 {
			s.PollAfterSeconds = int((remaining + time.Second - 1) / time.Second)
		}
	}
	return s
}

func (a *accountClient) status(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, AccountStatus, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return nil, a.state(), nil
}

func (a *accountClient) poll(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, AccountStatus, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.device == "" {
		return nil, a.state(), fmt.Errorf("no pending login")
	}
	if !time.Now().Before(a.expires) {
		a.device = ""
		return nil, a.state(), fmt.Errorf("authorization expired; start a new login")
	}
	if time.Now().Before(a.nextPoll) {
		return nil, a.state(), nil
	}
	a.nextPoll = time.Now().Add(a.interval)
	r, err := a.post(ctx, "device/token", map[string]string{"app_id": a.appID, "app_secret": a.secret, "device_code": a.device}, "")
	if err != nil {
		return nil, a.state(), err
	}
	switch *r.Code {
	case 37002, 37009:
		return nil, a.state(), nil
	case 37003:
		a.interval += 5 * time.Second
		a.nextPoll = time.Now().Add(a.interval)
		return nil, a.state(), nil
	case 0:
		if err := successful(r); err != nil {
			return nil, a.state(), err
		}
		if err := a.acceptTokens(r.Data); err != nil {
			a.device = ""
			return nil, a.state(), err
		}
		a.device = ""
		return nil, a.state(), nil
	default:
		a.device = ""
		return nil, a.state(), fmt.Errorf("device authorization stopped with code %d", *r.Code)
	}
}

func (a *accountClient) acceptTokens(data json.RawMessage) error {
	var tokens accountTokens
	if json.Unmarshal(data, &tokens) != nil || tokens.Access == "" || tokens.Refresh == "" || tokens.OpenID == "" || tokens.Expires <= time.Now().Unix() || tokens.RefreshExpires <= time.Now().Unix() {
		return fmt.Errorf("incomplete official token response")
	}
	for _, scope := range tokens.Scope {
		if scope == "basic_info" {
			a.tokens = tokens
			return nil
		}
	}
	return fmt.Errorf("basic_info was not granted")
}

func (a *accountClient) refresh(ctx context.Context) error {
	if a.tokens.Access == "" {
		return fmt.Errorf("authorize this Rednote application first")
	}
	if time.Now().Unix() < a.tokens.Expires {
		return nil
	}
	if time.Now().Unix() >= a.tokens.RefreshExpires {
		a.tokens = accountTokens{}
		return fmt.Errorf("authorization expired; sign in again")
	}
	r, err := a.post(ctx, "refresh_token", map[string]string{"app_id": a.appID, "refresh_token": a.tokens.Refresh}, "")
	if err != nil {
		return err
	}
	if err = successful(r); err != nil {
		return err
	}
	previous := a.tokens
	if err := a.acceptTokens(r.Data); err != nil {
		return err
	}
	if a.tokens.OpenID != previous.OpenID {
		a.tokens = accountTokens{}
		return fmt.Errorf("refresh returned a different account; local credentials cleared")
	}
	return nil
}

func (a *accountClient) profile(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, BasicProfile, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.refresh(ctx); err != nil {
		return nil, BasicProfile{}, err
	}
	r, err := a.post(ctx, "batch_get_min_user_info", struct{}{}, a.tokens.Access)
	if err != nil {
		return nil, BasicProfile{}, err
	}
	if err = successful(r); err != nil {
		return nil, BasicProfile{}, err
	}
	var profile BasicProfile
	if json.Unmarshal(r.Data, &profile) != nil || profile.OpenID == "" || profile.OpenID != a.tokens.OpenID {
		return nil, BasicProfile{}, fmt.Errorf("invalid or mismatched profile response")
	}
	return nil, profile, nil
}

func (a *accountClient) clear(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, AccountStatus, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.device = ""
	a.tokens = accountTokens{}
	s := a.state()
	s.Notice = "Local credentials and pending login cleared. Platform authorization was not revoked; manage it in the Xiaohongshu app."
	return nil, s, nil
}

func registerAccountTools(server *mcp.Server, a *accountClient) {
	mcp.AddTool(server, &mcp.Tool{Name: "rednote_account_status", Description: "Show local configuration and account session state without exposing credentials. No network request."}, a.status)
	mcp.AddTool(server, &mcp.Tool{Name: "rednote_login_begin", Description: "Start official basic_info device authorization using the operator's approved application. Return a verification link and user code; secret credentials remain in server memory."}, a.begin)
	mcp.AddTool(server, &mcp.Tool{Name: "rednote_login_poll", Description: "Check an existing device authorization once, respecting the official polling interval. Does not start a new login or expose tokens."}, a.poll)
	mcp.AddTool(server, &mcp.Tool{Name: "rednote_get_basic_profile", Description: "Read the authorized account's official basic profile. Refreshes expired access tokens in memory when possible."}, a.profile)
	mcp.AddTool(server, &mcp.Tool{Name: "rednote_clear_local_session", Description: "Discard this server's account credentials and pending login from memory. Does not revoke platform authorization."}, a.clear)
}
