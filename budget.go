package krato

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type BudgetChecker struct {
	baseURL    string
	projectKey string
	client     *http.Client
}

func NewBudgetChecker(baseURL, projectKey string) *BudgetChecker {
	return &BudgetChecker{
		baseURL:    baseURL,
		projectKey: projectKey,
		client:     &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *BudgetChecker) doPost(path string, body any) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.projectKey))
	req.Header.Set("Content-Type", "application/json")
	return c.client.Do(req)
}

type checkResponse struct {
	Status string `json:"status"`
	Used   int64  `json:"used"`
	Limit  int64  `json:"limit"`
	Cap    int64  `json:"cap"`
}

func (c *BudgetChecker) Check(userID, provider, model string) (string, BudgetInfo, error) {
	resp, err := c.doPost("/api/v1/internal/check", map[string]string{
		"user_id": userID, "provider": provider, "model": model,
	})
	if err != nil {
		return "normal", BudgetInfo{}, nil // fail-open
	}
	defer resp.Body.Close()

	var data checkResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "normal", BudgetInfo{}, nil
	}

	budget := BudgetInfo{Used: data.Used, Limit: data.Limit, Cap: data.Cap}

	if data.Status == "rejected" {
		return data.Status, budget, &BudgetExceededError{Used: data.Used, Limit: data.Limit, Cap: data.Cap}
	}

	return data.Status, budget, nil
}

func (c *BudgetChecker) Report(userID, provider, model string, inputTokens, outputTokens int64) {
	resp, err := c.doPost("/api/v1/internal/report", map[string]any{
		"user_id": userID, "provider": provider, "model": model,
		"input_tokens": inputTokens, "output_tokens": outputTokens,
	})
	if err != nil {
		return
	}
	resp.Body.Close()
}
