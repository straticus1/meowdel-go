package meowdel

// Message represents a conversation message
type Message struct {
	Role    string `json:"role"`    // "user" or "assistant"
	Content string `json:"content"`
}

// ChatRequest represents a chat API request
type ChatRequest struct {
	Message             string    `json:"message"`
	Personality         string    `json:"personality,omitempty"`
	UseBrainContext     bool      `json:"useBrainContext,omitempty"`
	ConversationHistory []Message `json:"conversationHistory,omitempty"`
}

// ChatResponse represents a chat API response
type ChatResponse struct {
	Message          string `json:"message"`
	Personality      string `json:"personality"`
	Timestamp        string `json:"timestamp,omitempty"`
	BrainContextUsed bool   `json:"brainContextUsed,omitempty"`
	TokensUsed       int    `json:"tokensUsed,omitempty"`
}

// CombineRequest represents a combine operations request
type CombineRequest struct {
	Query                string   `json:"query"`
	Operations           []string `json:"operations"`
	PrimaryPersonality   string   `json:"primaryPersonality,omitempty"`
	SecondaryPersonality string   `json:"secondaryPersonality,omitempty"`
}

// CombineResponse represents a combine operations response
type CombineResponse struct {
	Result               string   `json:"result"`
	Operations           []string `json:"operations"`
	PrimaryPersonality   string   `json:"primaryPersonality"`
	SecondaryPersonality string   `json:"secondaryPersonality"`
	Timestamp            string   `json:"timestamp,omitempty"`
	TokensUsed           int      `json:"tokensUsed,omitempty"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp string                 `json:"timestamp"`
	Checks    map[string]interface{} `json:"checks,omitempty"`
	Uptime    float64                `json:"uptime,omitempty"`
	Version   string                 `json:"version,omitempty"`
}
