package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/auth"
	"github.com/Liu-Yuqi-617/NUS-SEP-forum/backend/internal/store"
)

func TestRegisterAndProtectedTopicCreation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(store.NewMemory(), auth.New("test-secret-with-enough-entropy", time.Hour))

	register := request(t, router, http.MethodPost, "/api/auth/register", map[string]any{"username": "alice", "password": "password123"}, "")
	if register.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", register.Code, register.Body.String())
	}
	var response struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(register.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Token == "" {
		t.Fatal("expected JWT")
	}

	unauthorised := request(t, router, http.MethodPost, "/api/topics", map[string]any{"name": "Scholarships"}, "")
	if unauthorised.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorised status = %d", unauthorised.Code)
	}

	created := request(t, router, http.MethodPost, "/api/topics", map[string]any{"name": "Scholarships", "description": "Funding"}, response.Token)
	if created.Code != http.StatusCreated {
		t.Fatalf("create topic status = %d, body = %s", created.Code, created.Body.String())
	}
}

func request(t *testing.T, handler http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}
