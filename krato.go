package krato

type Options struct {
	ProjectKey string
	Provider   string
	APIKey     string
	BaseURL    string
	KratoURL   string
	Adapter    ProviderAdapter
}

type Client struct {
	adapter  ProviderAdapter
	provider string
	checker  *BudgetChecker
}

func New(opts Options) (*Client, error) {
	kratoURL := opts.KratoURL
	if kratoURL == "" {
		kratoURL = "http://localhost:8080"
	}

	checker := NewBudgetChecker(kratoURL, opts.ProjectKey)

	var adapter ProviderAdapter
	provider := opts.Provider

	if opts.Adapter != nil {
		adapter = opts.Adapter
		if provider == "" {
			provider = "custom"
		}
	} else {
		return nil, &ProviderError{Provider: provider + " (not yet wired — pass Adapter directly)"}
	}

	return &Client{
		adapter:  adapter,
		provider: provider,
		checker:  checker,
	}, nil
}

func (c *Client) Chat(userID, model string, messages []map[string]string, opts map[string]any) (*Response, error) {
	status, budget, err := c.checker.Check(userID, c.provider, model)
	if err != nil {
		return nil, err
	}

	result, err := c.adapter.Chat(model, messages, opts)
	if err != nil {
		return nil, err
	}

	usage := c.adapter.ExtractUsage(result)

	go c.checker.Report(userID, c.provider, model, usage.InputTokens, usage.OutputTokens)

	return &Response{
		Result:       result,
		BudgetStatus: status,
		Usage:        usage,
		Budget:       budget,
	}, nil
}

func (c *Client) ChatStream(userID, model string, messages []map[string]string, opts map[string]any) (*Stream, error) {
	status, budget, err := c.checker.Check(userID, c.provider, model)
	if err != nil {
		return nil, err
	}

	iter, err := c.adapter.ChatStream(model, messages, opts)
	if err != nil {
		return nil, err
	}

	reportFn := func(usage TokenUsage) {
		c.checker.Report(userID, c.provider, model, usage.InputTokens, usage.OutputTokens)
	}

	return NewStream(iter, status, budget, c.adapter.ExtractStreamUsage, reportFn), nil
}
