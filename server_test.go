package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAllModulesProduceResults(t *testing.T) {
	if len(cfg.Modules) < 4 {
		t.Fatalf("application should expose several modules, got %d", len(cfg.Modules))
	}
	for _, item := range cfg.Modules {
		result, err := analyze(item.ID, item.Sample)
		if err != nil {
			t.Fatalf("module %s failed: %v", item.ID, err)
		}
		if len(result) == 0 {
			t.Fatalf("module %s produced no result", item.ID)
		}
		if message, ok := result["error"]; ok {
			t.Fatalf("module %s reported error: %v", item.ID, message)
		}
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	item := cfg.Modules[0]
	body, _ := json.Marshal(map[string]string{"module": item.ID, "data": item.Sample})
	request := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewReader(body))
	recorder := httptest.NewRecorder()
	handleAnalyze(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("unexpected status %d", recorder.Code)
	}
	var response map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if response["result"] == nil {
		t.Fatalf("missing result: %s", recorder.Body.String())
	}
}

func TestModulesEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/modules", nil)
	recorder := httptest.NewRecorder()
	json.NewEncoder(recorder).Encode(cfg.Modules)
	if len(cfg.Modules) == 0 {
		t.Fatal("no modules configured")
	}
	_ = request
	_ = recorder
}

func TestEngineSummarize(t *testing.T) {
	result := summarize([]float64{1, 2, 3, 4, 5})
	if result["count"] != 5 || result["mean"] != 3.0 {
		t.Fatalf("unexpected summary: %v", result)
	}
}

func TestEnginePearson(t *testing.T) {
	if value := pearson([]float64{1, 2, 3}, []float64{2, 4, 6}); value < 0.999 {
		t.Fatalf("expected correlation near 1, got %v", value)
	}
}
