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
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"ok":true`) ||
		!strings.Contains(body, `"agente":"ara1092"`) || !strings.Contains(body, `"porta":10920`) {
		t.Fatal(body)
	}
}

func TestDemoAndMap(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Lagoa Seca") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"neighborhoods":[{"name":"X","households":100,"water_coverage_pct":60,"sewage_coverage_pct":30,"loss_pct":40,"septic_tank_pct":50}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/map", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"critical"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/map", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/map", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET /api/map should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1092") {
		t.Fatal("page")
	}
}
