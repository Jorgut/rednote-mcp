package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOfficialAccountLifecycle(t *testing.T) {
	const secret = "test-app-secret"
	const access = "test-access-token"
	const device = "test-device-secret"
	polls, refreshes := 0, 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Error("invalid request method or encoding")
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/sns/v1/oauth2/device/code":
			if payload["app_secret"] != secret {
				t.Error("missing application secret")
			}
			fmt.Fprintf(w, `{"code":0,"success":true,"data":{"device_code":%q,"user_code":"ABCD-EFGH","verification_uri_complete":"https://openaccount.xiaohongshu.com/device?user_code=ABCD-EFGH","expires_in":600,"interval":1}}`, device)
		case "/api/sns/v1/oauth2/device/token":
			polls++
			if payload["device_code"] != device {
				t.Error("incorrect device code")
			}
			if polls == 1 {
				fmt.Fprint(w, `{"code":37003,"success":false}`)
				return
			}
			fmt.Fprintf(w, `{"code":0,"success":true,"data":{"access_token":%q,"refresh_token":"test-refresh","open_id":"user-1","scope":["basic_info"],"expire_time":%d,"refresh_expire_time":%d}}`, access, time.Now().Add(time.Hour).Unix(), time.Now().Add(24*time.Hour).Unix())
		case "/api/sns/v1/oauth2/refresh_token":
			refreshes++
			fmt.Fprintf(w, `{"code":0,"success":true,"data":{"access_token":%q,"refresh_token":"test-refresh","open_id":"user-1","scope":["basic_info"],"expire_time":%d,"refresh_expire_time":%d}}`, access, time.Now().Add(time.Hour).Unix(), time.Now().Add(24*time.Hour).Unix())
		case "/api/sns/v1/oauth2/batch_get_min_user_info":
			if r.Header.Get("Authorization") != "Bearer "+access {
				t.Error("missing bearer")
			}
			fmt.Fprint(w, `{"code":0,"success":true,"data":{"open_id":"user-1","nickname":"Test"}}`)
		default:
			t.Error("unexpected endpoint", r.URL.Path)
			w.WriteHeader(404)
		}
	})
	a := &accountClient{appID: "app-1", secret: secret, base: "https://openaccount.xiaohongshu.com"}
	// Exercise HTTP encoding without opening a listener or contacting the platform.
	a.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, r)
		return recorder.Result(), nil
	})}
	ctx := context.Background()
	_, prompt, err := a.begin(ctx, nil, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if prompt.UserCode != "ABCD-EFGH" {
		t.Fatal(prompt)
	}
	_, _, err = a.begin(ctx, nil, struct{}{})
	if err == nil {
		t.Fatal("duplicate pending login allowed")
	}
	_, state, err := a.poll(ctx, nil, struct{}{})
	if err != nil || polls != 0 || state.PollAfterSeconds < 1 {
		t.Fatal("poll interval not enforced", state, err)
	}
	a.nextPoll = time.Time{}
	_, _, err = a.poll(ctx, nil, struct{}{})
	if err != nil || a.interval != 6*time.Second {
		t.Fatal("slow_down not enforced", err)
	}
	a.nextPoll = time.Time{}
	_, state, err = a.poll(ctx, nil, struct{}{})
	if err != nil || state.Status != "authorized" {
		t.Fatal(state, err)
	}
	encoded, _ := json.Marshal([]any{prompt, state})
	for _, s := range []string{secret, access, device, "test-refresh"} {
		if strings.Contains(string(encoded), s) {
			t.Fatal("secret in tool output")
		}
	}
	a.tokens.Expires = time.Now().Add(-time.Minute).Unix()
	_, profile, err := a.profile(ctx, nil, struct{}{})
	if err != nil || profile.Nickname != "Test" || refreshes != 1 {
		t.Fatal(profile, err)
	}
	_, state, err = a.clear(ctx, nil, struct{}{})
	if err != nil || state.Status != "signed_out" || a.tokens.Access != "" || a.device != "" {
		t.Fatal("local clear failed")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAccountMissingConfigAndInvalidResponse(t *testing.T) {
	a := &accountClient{}
	if _, _, err := a.begin(context.Background(), nil, struct{}{}); err == nil {
		t.Fatal("missing config accepted")
	}
	a.appID = "app"
	a.secret = "secret"
	a.base = "https://openaccount.xiaohongshu.com"
	a.http = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: http.NoBody}, nil
	})}
	if _, _, err := a.begin(context.Background(), nil, struct{}{}); err == nil {
		t.Fatal("malformed response accepted")
	}
	a.device = "expired"
	a.expires = time.Now().Add(-time.Second)
	if _, _, err := a.poll(context.Background(), nil, struct{}{}); err == nil || a.device != "" {
		t.Fatal("expired device retained")
	}
}
