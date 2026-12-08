package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/simoouahbiGHALINOA/eco-community-command-center/internal/commandcenter"
)

func TestHealthEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	newHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestExecuteEndpoint(t *testing.T) {
	body := `[{"ID":"high","Action":"community-event","Priority":9},{"ID":"low","Action":"community-event","Priority":2}]`
	request := httptest.NewRequest(http.MethodPost, "/execute", strings.NewReader(body))
	response := httptest.NewRecorder()
	newHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var result commandcenter.Result
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Accepted) != 2 || result.Accepted[0].ID != "high" {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestExecuteEndpointRejectsInvalidCommand(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/execute", strings.NewReader(`[{"ID":"","Action":"community-event","Priority":1}]`))
	response := httptest.NewRecorder()
	newHandler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}
