package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1156"`) ||
		!strings.Contains(rec.Body.String(), `"porta":11560`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndGuide(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), `"urgent_count":4`) ||
		!strings.Contains(rec.Body.String(), "guide_safety_toddler") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"perguntas":[{"idade_meses":8,"tema":"sleep","urgencia":4}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"faixa":"baby"`) {
		t.Fatal(rec.Body.String())
	}
	for _, bad := range []string{"{bad", `{"perguntas":[{"idade_meses":8,"tema":"x","urgencia":4}]}`} {
		rec = httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/guide", strings.NewReader(bad)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad input %s should 400, got %d", bad, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/guide", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET /api/guide should 405")
	}
}
