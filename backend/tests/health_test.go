package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"pulsevote/backend/config"
	"pulsevote/backend/routes"
)

func TestHealthEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := config.Load()
	router := routes.SetupRouter(cfg)

	endpoints := []string{"/health", "/api/v1/health"}
	for _, endpoint := range endpoints {
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected status 200, got %d", endpoint, rec.Code)
		}

		var body struct {
			Success bool           `json:"success"`
			Message string         `json:"message"`
			Data    map[string]any `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s returned invalid JSON: %v", endpoint, err)
		}

		if !body.Success {
			t.Fatalf("GET %s expected success=true, got false", endpoint)
		}
		if body.Data["status"] != "ok" {
			t.Fatalf("GET %s expected data.status='ok', got %v", endpoint, body.Data["status"])
		}
	}
}
