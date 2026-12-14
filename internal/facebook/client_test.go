package facebook

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreatePost(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/123/feed" {
			t.Errorf("path %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("message") != "hello" || r.Form.Get("access_token") != "tok" {
			t.Errorf("form %v", r.Form)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "123_9"})
	}))
	defer srv.Close()
	c := &Client{PageID: "123", Token: "tok", BaseURL: srv.URL, HTTP: srv.Client()}
	id, err := c.CreatePost(context.Background(), "hello", "")
	if err != nil {
		t.Fatal(err)
	}
	if id != "123_9" {
		t.Fatalf("id %s", id)
	}
}

func TestErrorRedactsToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"error":{"message":"bad tok-secret","code":190}}`)
	}))
	defer srv.Close()
	c := &Client{PageID: "1", Token: "tok-secret", BaseURL: srv.URL, HTTP: srv.Client()}
	_, err := c.CreatePost(context.Background(), "x", "")
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), "tok-secret") {
		t.Fatalf("token leaked: %v", err)
	}
}

func TestFromEnvMissing(t *testing.T) {
	t.Setenv("FB_PAGE_ID", "")
	t.Setenv("FB_PAGE_TOKEN", "")
	t.Setenv("FACEBOOK_PAGE_ID", "")
	t.Setenv("FACEBOOK_PAGE_TOKEN", "")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected missing env error")
	}
}

func TestFromEnvAliases(t *testing.T) {
	t.Setenv("FB_PAGE_ID", "")
	t.Setenv("FB_PAGE_TOKEN", "")
	t.Setenv("FACEBOOK_PAGE_ID", "99")
	t.Setenv("FACEBOOK_PAGE_TOKEN", "abc")
	c, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if c.PageID != "99" || c.Token != "abc" {
		t.Fatalf("%+v", c)
	}
}
