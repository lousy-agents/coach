package reviewrun

import "encoding/json"

// These are the parts of Claude Code's stream-json events that the study reads.

type streamEvent struct {
	Type            string          `json:"type"`
	Subtype         string          `json:"subtype"`
	SessionID       string          `json:"session_id"`
	ParentToolUseID *string         `json:"parent_tool_use_id"`
	Event           json.RawMessage `json:"event"`
	RateLimitInfo   *rateLimitInfo  `json:"rate_limit_info"`
	hookEvent
	resultEvent
}

type hookEvent struct {
	HookID    string `json:"hook_id"`
	HookEvent string `json:"hook_event"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  *int64 `json:"exit_code"`
}

type resultEvent struct {
	IsError        bool                  `json:"is_error"`
	APIErrorStatus *int                  `json:"api_error_status"`
	TerminalReason string                `json:"terminal_reason"`
	StopReason     string                `json:"stop_reason"`
	Result         string                `json:"result"`
	NumTurns       *int64                `json:"num_turns"`
	ModelUsage     map[string]modelUsage `json:"modelUsage"`
}

type modelUsage struct {
	InputTokens  *int64 `json:"inputTokens"`
	OutputTokens *int64 `json:"outputTokens"`
	CacheRead    *int64 `json:"cacheReadInputTokens"`
	CacheWrite   *int64 `json:"cacheCreationInputTokens"`
	CacheWrite1h *int64 `json:"cacheCreationEphemeral1hInputTokens"`
}

type rateLimitInfo struct {
	Status         string                 `json:"status"`
	ResetsAt       int64                  `json:"resetsAt"`
	IsUsingOverage bool                   `json:"isUsingOverage"`
	UnifiedWindows map[string]usageWindow `json:"unifiedWindows"`
}

type usageWindow struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    int64   `json:"resetsAt"`
}

type apiEvent struct {
	Type    string `json:"type"`
	Message struct {
		Model string    `json:"model"`
		Usage *apiUsage `json:"usage"`
	} `json:"message"`
	Usage *apiUsage `json:"usage"`
}

type apiUsage struct {
	InputTokens   *int64 `json:"input_tokens"`
	OutputTokens  *int64 `json:"output_tokens"`
	CacheRead     *int64 `json:"cache_read_input_tokens"`
	CacheWrite    *int64 `json:"cache_creation_input_tokens"`
	CacheCreation *struct {
		OneHour *int64 `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
}
