package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Client{Host: server.URL, Token: "t", Project: "p1", HTTP: server.Client()}
}

func TestGetSendsTheBearerToken(t *testing.T) {
	var auth string
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(Flag{Key: "beta"})
	})
	if _, err := client.Get(context.Background(), "beta"); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer t" {
		t.Fatalf("authorization = %q", auth)
	}
}

func TestGetReportsAMissingFlag(t *testing.T) {
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"no such flag"}}`))
	})
	_, err := client.Get(context.Background(), "gone")
	if !NotFound(err) {
		t.Fatalf("err = %v", err)
	}
}

func TestListReadsEveryPage(t *testing.T) {
	calls := 0
	client := serve(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		batch := make([]Flag, 0, 100)
		if calls == 1 {
			for i := 0; i < 100; i++ {
				batch = append(batch, Flag{Key: "f"})
			}
		}
		_ = json.NewEncoder(w).Encode(batch)
	})
	flags, err := client.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(flags) != 100 || calls != 2 {
		t.Fatalf("flags = %d, calls = %d", len(flags), calls)
	}
}
