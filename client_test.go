package main

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestChannelsSendsBearerAndRetries429(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/channels" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("unexpected request %s %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`[{"id":"c1","provider":"x","name":"Me","status":"active"}]`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Key: "k", HTTP: srv.Client()}
	list, err := c.Channels()
	if err != nil || len(list) != 1 || list[0].ID != "c1" || calls.Load() != 2 {
		t.Fatalf("got %v %v after %d calls", list, err, calls.Load())
	}
}

func TestErrorKeepsStatusAndBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`{"code":"FORBIDDEN"}`))
	}))
	defer srv.Close()
	_, err := (&Client{BaseURL: srv.URL, Key: "k", HTTP: srv.Client()}).Channels()
	if e, ok := err.(*APIError); !ok || e.Status != 403 {
		t.Fatalf("got %v", err)
	}
}
