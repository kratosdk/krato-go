package krato

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBudgetChecker_CheckNormal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"status": "normal", "used": 500, "limit": 1000, "cap": 200,
		})
	}))
	defer srv.Close()

	checker := NewBudgetChecker(srv.URL, "test-key")
	status, budget, err := checker.Check("user1", "openai", "gpt-4")
	if err != nil {
		t.Fatal(err)
	}
	if status != "normal" {
		t.Errorf("expected normal, got %s", status)
	}
	if budget.Used != 500 || budget.Limit != 1000 || budget.Cap != 200 {
		t.Errorf("unexpected budget: %+v", budget)
	}
}

func TestBudgetChecker_CheckWarning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"status": "warning", "used": 1050, "limit": 1000, "cap": 200,
		})
	}))
	defer srv.Close()

	checker := NewBudgetChecker(srv.URL, "test-key")
	status, _, err := checker.Check("user1", "openai", "gpt-4")
	if err != nil {
		t.Fatal(err)
	}
	if status != "warning" {
		t.Errorf("expected warning, got %s", status)
	}
}

func TestBudgetChecker_CheckRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"status": "rejected", "used": 1300, "limit": 1000, "cap": 200,
		})
	}))
	defer srv.Close()

	checker := NewBudgetChecker(srv.URL, "test-key")
	_, _, err := checker.Check("user1", "openai", "gpt-4")
	if err == nil {
		t.Fatal("expected error")
	}
	budgetErr, ok := err.(*BudgetExceededError)
	if !ok {
		t.Fatalf("expected BudgetExceededError, got %T", err)
	}
	if budgetErr.Used != 1300 {
		t.Errorf("expected used=1300, got %d", budgetErr.Used)
	}
}

func TestBudgetChecker_CheckFailOpen(t *testing.T) {
	checker := NewBudgetChecker("http://localhost:1", "test-key") // invalid port
	status, budget, err := checker.Check("user1", "openai", "gpt-4")
	if err != nil {
		t.Fatal("expected fail-open, got error:", err)
	}
	if status != "normal" {
		t.Errorf("expected normal on fail-open, got %s", status)
	}
	if budget.Limit != 0 {
		t.Errorf("expected limit=0 on fail-open")
	}
}

func TestBudgetChecker_Report(t *testing.T) {
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&received)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	checker := NewBudgetChecker(srv.URL, "test-key")
	checker.Report("user1", "openai", "gpt-4", 100, 50)

	if int(received["input_tokens"].(float64)) != 100 {
		t.Errorf("expected input_tokens=100, got %v", received["input_tokens"])
	}
}

func TestBudgetChecker_ReportFailSilent(t *testing.T) {
	checker := NewBudgetChecker("http://localhost:1", "test-key")
	checker.Report("user1", "openai", "gpt-4", 100, 50) // should not panic
}
