package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ToolCall struct {
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	Response  string          `json:"response,omitempty"`
}

type ParsedResponse struct {
	ToolCall *ToolCall
	Response string
	IsTool   bool
}

func ParseLLMResponse(raw string) (*ParsedResponse, error) {
	cleaned := cleanJSON(raw)

	var tc ToolCall
	if err := json.Unmarshal([]byte(cleaned), &tc); err != nil {
		return &ParsedResponse{
			Response: raw,
			IsTool:   false,
		}, nil
	}

	if tc.Tool != "" {
		return &ParsedResponse{
			ToolCall: &tc,
			IsTool:   true,
		}, nil
	}

	if tc.Response != "" {
		return &ParsedResponse{
			Response: tc.Response,
			IsTool:   false,
		}, nil
	}

	return &ParsedResponse{
		Response: raw,
		IsTool:   false,
	}, nil
}

func cleanJSON(raw string) string {
	raw = strings.TrimSpace(raw)

	if !strings.HasPrefix(raw, "{") {
		if start := strings.Index(raw, "{"); start >= 0 {
			if end := strings.LastIndex(raw, "}"); end > start {
				raw = raw[start : end+1]
			}
		}
	}

	return raw
}

func ValidateToolCall(tc *ToolCall, tools []ToolDefinition) error {
	if tc.Tool == "" {
		return fmt.Errorf("tool name is empty")
	}
	found := false
	for _, t := range tools {
		if t.Name == tc.Tool {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("unknown tool: %s", tc.Tool)
	}
	return nil
}
