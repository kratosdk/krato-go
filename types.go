package krato

type TokenUsage struct {
	InputTokens  int64 `json:"input_tokens"`
	OutputTokens int64 `json:"output_tokens"`
}

type BudgetInfo struct {
	Used  int64 `json:"used"`
	Limit int64 `json:"limit"`
	Cap   int64 `json:"cap"`
}

type Response struct {
	Result       any        `json:"result"`
	BudgetStatus string     `json:"budget_status"`
	Usage        TokenUsage `json:"usage"`
	Budget       BudgetInfo `json:"budget"`
}

type Stream struct {
	chunks         []any
	budgetStatus   string
	budget         BudgetInfo
	iter           func() (any, bool)
	extractUsageFn func([]any) TokenUsage
	reportFn       func(TokenUsage)
	usage          *TokenUsage
	exhausted      bool
}

func NewStream(
	iter func() (any, bool),
	budgetStatus string,
	budget BudgetInfo,
	extractUsageFn func([]any) TokenUsage,
	reportFn func(TokenUsage),
) *Stream {
	return &Stream{
		iter:           iter,
		budgetStatus:   budgetStatus,
		budget:         budget,
		extractUsageFn: extractUsageFn,
		reportFn:       reportFn,
	}
}

func (s *Stream) BudgetStatus() string { return s.budgetStatus }
func (s *Stream) Budget() BudgetInfo   { return s.budget }

func (s *Stream) Next() (any, bool) {
	chunk, ok := s.iter()
	if !ok {
		if !s.exhausted {
			s.exhausted = true
			usage := s.extractUsageFn(s.chunks)
			s.usage = &usage
			s.reportFn(usage)
		}
		return nil, false
	}
	s.chunks = append(s.chunks, chunk)
	return chunk, true
}

func (s *Stream) Usage() (TokenUsage, error) {
	if !s.exhausted {
		return TokenUsage{}, ErrStreamNotExhausted
	}
	return *s.usage, nil
}
