package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudstreet-dev/REST-gRPC-in-33-Languages/code/go/internal/services"
	"github.com/gin-gonic/gin"
)

func healthVersion(t *testing.T) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	NewHandler(services.NewTaskService()).RegisterRoutes(router)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	v, _ := body["version"].(string)
	return v
}

func TestHealthReportsDefaultVersion(t *testing.T) {
	if got := healthVersion(t); got != Version {
		t.Fatalf("version = %q, want %q", got, Version)
	}
	if Version != "1.1.0" {
		t.Fatalf("default Version = %q, want 1.1.0", Version)
	}
}

func TestHealthReportsOverriddenVersion(t *testing.T) {
	old := Version
	defer func() { Version = old }()
	Version = "9.9.9-test"
	if got := healthVersion(t); got != "9.9.9-test" {
		t.Fatalf("version = %q, want 9.9.9-test", got)
	}
}
