package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/microservices-platform/ai-agent/internal/llm"
	"github.com/microservices-platform/ai-agent/internal/memory"
	"github.com/microservices-platform/shared/logger"
)

type Agent struct {
	llmProvider llm.LLMProvider
	memRepo     memory.MemoryRepository
	mcpURL      string
	sessionID   string
	convMem     *llm.ConversationMemory
	tools       []llm.ToolDefinition
}

func New(llmProvider llm.LLMProvider, memRepo memory.MemoryRepository, mcpURL string) *Agent {
	return &Agent{
		llmProvider: llmProvider,
		memRepo:     memRepo,
		mcpURL:      mcpURL,
		convMem:     llm.NewConversationMemory(),
	}
}

func (a *Agent) SetSessionID(id string) {
	a.sessionID = id
}

func (a *Agent) RefreshTools(ctx context.Context) error {
	tools, err := a.fetchTools(ctx)
	if err != nil {
		return err
	}
	a.tools = tools
	return nil
}

type ProcessResult struct {
	Response   string `json:"response"`
	ToolUsed   string `json:"tool_used,omitempty"`
	ToolInput  string `json:"tool_input,omitempty"`
	ToolResult string `json:"tool_result,omitempty"`
}

func (a *Agent) Process(ctx context.Context, userMessage string, maxSteps int) (*ProcessResult, error) {
	if a.tools == nil {
		if err := a.RefreshTools(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh tools: %w", err)
		}
	}

	systemPrompt := llm.BuildSystemPrompt(a.tools)
	history := a.convMem.GetHistory()
	conversationPrompt := llm.BuildConversationPrompt(history, userMessage)
	fullPrompt := systemPrompt + "\n\n" + conversationPrompt

	llmResponse, err := a.llmProvider.Generate(ctx, fullPrompt)
	if err != nil {
		return nil, fmt.Errorf("LLM generation failed: %w", err)
	}

	parsed, err := llm.ParseLLMResponse(llmResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	if !parsed.IsTool {
		a.convMem.Add(userMessage, parsed.Response)
		if a.memRepo != nil && a.sessionID != "" {
			a.memRepo.SaveConversation(ctx, &memory.ConversationRecord{
				SessionID: a.sessionID,
				UserMsg:   userMessage,
				AgentMsg:  parsed.Response,
			})
		}
		return &ProcessResult{Response: parsed.Response}, nil
	}

	toolCall := parsed.ToolCall
	logger.Info("Agent selected tool: %s", toolCall.Tool)

	toolResult, err := a.executeTool(ctx, toolCall)
	if err != nil {
		errMsg := fmt.Sprintf("Tool execution failed: %v", err)
		a.convMem.Add(userMessage, errMsg)
		return &ProcessResult{Response: errMsg, ToolUsed: toolCall.Tool, ToolInput: string(toolCall.Arguments)}, nil
	}

	if a.memRepo != nil && a.sessionID != "" {
		a.memRepo.SaveConversation(ctx, &memory.ConversationRecord{
			SessionID: a.sessionID,
			UserMsg:   userMessage,
			AgentMsg:  toolResult,
			ToolUsed:  toolCall.Tool,
			ToolInput: string(toolCall.Arguments),
		})
		a.memRepo.SaveToolExecution(ctx, &memory.ToolExecutionRecord{
			SessionID: a.sessionID,
			ToolName:  toolCall.Tool,
			Input:     string(toolCall.Arguments),
			Output:    toolResult,
			Success:   true,
		})
	}

	maxSteps--
	if maxSteps > 0 {
		followUp := fmt.Sprintf("The tool %s returned: %s\n\nWhat should I do next? Based on the user's original request: %s",
			toolCall.Tool, toolResult, userMessage)
		return a.Process(ctx, followUp, maxSteps-1)
	}

	summary := fmt.Sprintf("Executed tool '%s' with result: %s", toolCall.Tool, toolResult)
	a.convMem.Add(userMessage, summary)
	return &ProcessResult{
		Response:   summary,
		ToolUsed:   toolCall.Tool,
		ToolInput:  string(toolCall.Arguments),
		ToolResult: toolResult,
	}, nil
}

func (a *Agent) executeTool(ctx context.Context, tc *llm.ToolCall) (string, error) {
	callPayload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "call_tool",
		"params": map[string]interface{}{
			"name":      tc.Tool,
			"arguments": tc.Arguments,
		},
	}

	body, err := json.Marshal(callPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal MCP request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", a.mcpURL+"/mcp", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("failed to create MCP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("MCP request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read MCP response: %w", err)
	}

	var rpcResp struct {
		Result *struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError,omitempty"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return "", fmt.Errorf("failed to parse MCP response: %w", err)
	}

	if rpcResp.Error != nil {
		return "", fmt.Errorf("MCP error: %s", rpcResp.Error.Message)
	}

	if rpcResp.Result != nil {
		if rpcResp.Result.IsError && len(rpcResp.Result.Content) > 0 {
			return "", fmt.Errorf("%s", rpcResp.Result.Content[0].Text)
		}
		if len(rpcResp.Result.Content) > 0 {
			return rpcResp.Result.Content[0].Text, nil
		}
	}

	return "Tool executed successfully", nil
}

func (a *Agent) fetchTools(ctx context.Context) ([]llm.ToolDefinition, error) {
	callPayload := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "list_tools",
		"params":  map[string]interface{}{},
	}

	body, err := json.Marshal(callPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal list_tools request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", a.mcpURL+"/mcp", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create list_tools request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list_tools request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read list_tools response: %w", err)
	}

	var rpcResp struct {
		Result *struct {
			Tools []struct {
				Name        string          `json:"name"`
				Description string          `json:"description"`
				InputSchema json.RawMessage `json:"input_schema"`
			} `json:"tools"`
		} `json:"result"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		// Try direct GET /tools endpoint
		return a.fetchToolsDirect(ctx)
	}

	if rpcResp.Error != nil {
		return nil, fmt.Errorf("MCP error listing tools: %s", rpcResp.Error.Message)
	}

	if rpcResp.Result == nil {
		// Try direct GET /tools endpoint
		return a.fetchToolsDirect(ctx)
	}

	var tools []llm.ToolDefinition
	for _, t := range rpcResp.Result.Tools {
		tools = append(tools, llm.ToolDefinition{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: string(t.InputSchema),
		})
	}
	return tools, nil
}

func (a *Agent) fetchToolsDirect(ctx context.Context) ([]llm.ToolDefinition, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", a.mcpURL+"/tools", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create tools request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tools request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read tools response: %w", err)
	}

	var apiResp struct {
		Success bool              `json:"success"`
		Data    []json.RawMessage `json:"data"`
	}

	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse tools response: %w", err)
	}

	if !apiResp.Success || apiResp.Data == nil {
		return nil, fmt.Errorf("no tools data available")
	}

	var tools []llm.ToolDefinition
	for _, item := range apiResp.Data {
		var t struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			InputSchema json.RawMessage `json:"input_schema"`
		}
		if err := json.Unmarshal(item, &t); err != nil {
			continue
		}
		tools = append(tools, llm.ToolDefinition{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: string(t.InputSchema),
		})
	}
	return tools, nil
}
