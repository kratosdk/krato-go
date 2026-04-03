package krato

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// --- Mock adapter ---

type mockAdapter struct {
	chatResult any
	streamData []any
	usage      TokenUsage
}

func (m *mockAdapter) Chat(model string, messages []map[string]string, opts map[string]any) (any, error) {
	return m.chatResult, nil
}

func (m *mockAdapter) ChatStream(model string, messages []map[string]string, opts map[string]any) (func() (any, bool), error) {
	i := 0
	return func() (any, bool) {
		if i >= len(m.streamData) {
			return nil, false
		}
		chunk := m.streamData[i]
		i++
		return chunk, true
	}, nil
}

func (m *mockAdapter) ExtractUsage(response any) TokenUsage {
	return m.usage
}

func (m *mockAdapter) ExtractStreamUsage(chunks []any) TokenUsage {
	return m.usage
}

// --- Helper: mock Krato backend ---

func mockBackend(status string, used, limit, cap int64) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/internal/check" {
			json.NewEncoder(w).Encode(map[string]any{
				"status": status, "used": used, "limit": limit, "cap": cap,
			})
		} else {
			w.WriteHeader(200)
		}
	}))
}

func TestClient_ChatNormal(t *testing.T) {
	srv := mockBackend("normal", 500, 1000, 200)
	defer srv.Close()

	adapter := &mockAdapter{
		chatResult: "hello",
		usage:      TokenUsage{InputTokens: 100, OutputTokens: 50},
	}

	client, err := New(Options{
		ProjectKey: "test-key",
		KratoURL:   srv.URL,
		Adapter:    adapter,
	})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.Chat("u1", "gpt-4", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.BudgetStatus != "normal" {
		t.Errorf("expected normal, got %s", resp.BudgetStatus)
	}
	if resp.Usage.InputTokens != 100 {
		t.Errorf("expected input=100, got %d", resp.Usage.InputTokens)
	}
	if resp.Budget.Used != 500 {
		t.Errorf("expected used=500, got %d", resp.Budget.Used)
	}
}

func TestClient_ChatRejected(t *testing.T) {
	srv := mockBackend("rejected", 1300, 1000, 200)
	defer srv.Close()

	adapter := &mockAdapter{}
	client, err := New(Options{
		ProjectKey: "test-key",
		KratoURL:   srv.URL,
		Adapter:    adapter,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Chat("u1", "gpt-4", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := err.(*BudgetExceededError); !ok {
		t.Errorf("expected BudgetExceededError, got %T", err)
	}
}

func TestClient_ChatStream(t *testing.T) {
	srv := mockBackend("normal", 500, 1000, 200)
	defer srv.Close()

	adapter := &mockAdapter{
		streamData: []any{"c1", "c2"},
		usage:      TokenUsage{InputTokens: 100, OutputTokens: 50},
	}

	client, err := New(Options{
		ProjectKey: "test-key",
		KratoURL:   srv.URL,
		Adapter:    adapter,
	})
	if err != nil {
		t.Fatal(err)
	}

	stream, err := client.ChatStream("u1", "gpt-4", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if stream.BudgetStatus() != "normal" {
		t.Errorf("expected normal, got %s", stream.BudgetStatus())
	}

	var chunks []any
	for {
		chunk, ok := stream.Next()
		if !ok {
			break
		}
		chunks = append(chunks, chunk)
	}
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks, got %d", len(chunks))
	}

	usage, err := stream.Usage()
	if err != nil {
		t.Fatal(err)
	}
	if usage.InputTokens != 100 {
		t.Errorf("expected input=100, got %d", usage.InputTokens)
	}
}

func TestClient_UnknownProvider(t *testing.T) {
	_, err := New(Options{
		ProjectKey: "test-key",
		Provider:   "unknown",
		APIKey:     "k",
	})
	if err == nil {
		t.Error("expected error for unknown provider without adapter")
	}
	if _, ok := err.(*ProviderError); !ok {
		t.Errorf("expected ProviderError, got %T", err)
	}
}
