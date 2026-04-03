package krato

type ProviderAdapter interface {
	Chat(model string, messages []map[string]string, opts map[string]any) (any, error)
	ChatStream(model string, messages []map[string]string, opts map[string]any) (func() (any, bool), error)
	ExtractUsage(response any) TokenUsage
	ExtractStreamUsage(chunks []any) TokenUsage
}
