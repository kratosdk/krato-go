# krato-go

LLM budget control SDK for Go. Set per-user token limits and track usage across LLM providers.

## Install

```bash
go get github.com/kratosdk/krato-go
```

## Quick Start

```go
package main

import (
    "fmt"
    krato "github.com/kratosdk/krato-go"
)

func main() {
    client, err := krato.New(krato.Options{
        ProjectKey: "krato_xxx",
        KratoURL:   "http://localhost:8080",
        Adapter:    myAdapter, // implement krato.ProviderAdapter
    })
    if err != nil {
        panic(err)
    }

    resp, err := client.Chat("user_123", "gpt-4o", []map[string]string{
        {"role": "user", "content": "Hello!"},
    }, nil)
    if err != nil {
        panic(err)
    }

    fmt.Println(resp.BudgetStatus) // "normal" | "warning" | "rejected"
    fmt.Println(resp.Usage)        // TokenUsage{InputTokens: 12, OutputTokens: 8}
}
```

## Streaming

```go
stream, err := client.ChatStream("user_123", "gpt-4o", messages, nil)
if err != nil {
    panic(err)
}

for {
    chunk, ok := stream.Next()
    if !ok {
        break
    }
    fmt.Print(chunk)
}

usage, _ := stream.Usage()
fmt.Println(usage) // TokenUsage{InputTokens: 15, OutputTokens: 230}
```

## Custom Adapter

The Go SDK requires you to provide a `ProviderAdapter` implementation:

```go
type ProviderAdapter interface {
    Chat(model string, messages []map[string]string, opts map[string]any) (any, error)
    ChatStream(model string, messages []map[string]string, opts map[string]any) (func() (any, bool), error)
    ExtractUsage(response any) TokenUsage
    ExtractStreamUsage(chunks []any) TokenUsage
}
```

Example with the OpenAI Go SDK:

```go
type OpenAIAdapter struct {
    client *openai.Client
}

func (a *OpenAIAdapter) Chat(model string, messages []map[string]string, opts map[string]any) (any, error) {
    // Convert messages and call a.client.Chat.Completions.New(...)
}

func (a *OpenAIAdapter) ExtractUsage(response any) krato.TokenUsage {
    resp := response.(*openai.ChatCompletion)
    return krato.TokenUsage{
        InputTokens:  int64(resp.Usage.PromptTokens),
        OutputTokens: int64(resp.Usage.CompletionTokens),
    }
}
// ... implement remaining methods
```

## Budget Status

| Status | Meaning |
|--------|---------|
| `normal` | Within the configured limit |
| `warning` | Exceeded limit, within elastic cap |
| `rejected` | Exceeded limit + cap — returns `BudgetExceededError` |

```go
resp, err := client.Chat("user_123", "gpt-4o", messages, nil)
if err != nil {
    var budgetErr *krato.BudgetExceededError
    if errors.As(err, &budgetErr) {
        fmt.Printf("Budget exceeded: %d/%d tokens\n", budgetErr.Used, budgetErr.Limit)
    }
}
```

## License

MIT
