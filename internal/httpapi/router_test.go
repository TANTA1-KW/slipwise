package httpapi

import (
	"embed"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"slipwise/internal/config"
)

//go:embed router.go
var testFS embed.FS

func TestHealthEndpoint(t *testing.T) {
	app, err := NewApp(config.Load(), testFS)
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var payload struct {
		Status string `json:"status"`
		App    string `json:"app"`
		Stack  string `json:"stack"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode error = %v", err)
	}
	if payload.Status != "ok" || payload.App != "slipwise" || payload.Stack != "fiber" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}
