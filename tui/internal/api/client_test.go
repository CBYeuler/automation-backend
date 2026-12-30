package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mock(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	c, err := New(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestContract(t *testing.T) {
	const item = `{"ID":7,"name":"Mill","config_json":"{}","status":"Idle","simulated_runs":11,"last_simulated":"2026-01-02T12:00:00Z"}`
	c := mock(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /health":
			fmt.Fprint(w, `{"status":"OK"}`)
		case "GET /api/v1/machines":
			fmt.Fprint(w, "["+item+"]")
		case "POST /api/v1/machines", "PUT /api/v1/machines/7":
			var body map[string]string
			if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&body) != nil || body["name"] != "Mill" || body["config_json"] != "{}" {
				t.Error("invalid payload", body)
			}
			if r.Method == "POST" {
				if body["status"] != "Idle" {
					t.Error(body)
				}
				w.WriteHeader(201)
			} else if len(body) != 2 {
				t.Error("unexpected write fields", body)
			}
			fmt.Fprint(w, item)
		case "DELETE /api/v1/machines/7":
			w.WriteHeader(204)
		default:
			t.Error(r.Method, r.URL)
			w.WriteHeader(404)
		}
	})
	ctx := context.Background()
	if err := c.Health(ctx); err != nil {
		t.Fatal(err)
	}
	items, err := c.List(ctx)
	if err != nil || len(items) != 1 || items[0].Runs != 11 || items[0].Last.IsZero() {
		t.Fatal(items, err)
	}
	m, err := c.Create(ctx, items[0].Input)
	if err != nil || m.ID != 7 {
		t.Fatal(m, err)
	}
	m.Status = ""
	updated, err := c.Update(ctx, m.ID, m.Input)
	if err != nil || updated.Status != "Idle" {
		t.Fatal(updated, err)
	}
	if err := c.Delete(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
}

func TestFailures(t *testing.T) {
	if _, err := New("file:///abc"); err == nil {
		t.Fatal("accepted invalid server")
	}
	c := mock(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "DELETE":
			http.Error(w, `{"error":"Machine not found"}`, 404)
		case "POST":
			http.Error(w, `{"error":"Machine name already exists"}`, 409)
		default:
			fmt.Fprint(w, `{"status":"DOWN"}`)
		}
	})
	ctx := context.Background()
	if c.Health(ctx) == nil {
		t.Fatal("unhealthy server")
	}
	if _, err := c.List(ctx); err == nil {
		t.Fatal("invalid list")
	}
	if _, err := c.Create(ctx, Input{}); err == nil || !strings.Contains(err.Error(), "409: Machine name already exists") {
		t.Fatal(err)
	}
	if err := c.Delete(ctx, 22); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatal(err)
	}
}

func TestCancelInFlight(t *testing.T) {
	started := make(chan struct{})
	c := mock(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("request not cancelled")
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := c.List(ctx); done <- err }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request never started")
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
