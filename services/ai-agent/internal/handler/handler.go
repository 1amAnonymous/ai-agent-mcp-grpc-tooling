package handler

import (
	"encoding/json"
	"net/http"

	"github.com/microservices-platform/ai-agent/internal/agent"
	"github.com/microservices-platform/shared/logger"
	"github.com/microservices-platform/shared/response"
)

type AgentHandler struct {
	agent *agent.Agent
}

func NewAgentHandler(a *agent.Agent) *AgentHandler {
	return &AgentHandler{agent: a}
}

type chatRequest struct {
	Message   string `json:"message"`
	SessionID string `json:"session_id"`
}

type chatResponse struct {
	Response   string `json:"response"`
	ToolUsed   string `json:"tool_used,omitempty"`
	ToolInput  string `json:"tool_input,omitempty"`
	ToolResult string `json:"tool_result,omitempty"`
}

func (h *AgentHandler) Chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Message == "" {
		response.Error(w, http.StatusBadRequest, "message is required")
		return
	}

	if req.SessionID == "" {
		req.SessionID = "default-session"
	}

	h.agent.SetSessionID(req.SessionID)

	result, err := h.agent.Process(r.Context(), req.Message, 3)
	if err != nil {
		logger.Error("Agent processing failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "agent processing failed: "+err.Error())
		return
	}

	response.JSON(w, http.StatusOK, chatResponse{
		Response:   result.Response,
		ToolUsed:   result.ToolUsed,
		ToolInput:  result.ToolInput,
		ToolResult: result.ToolResult,
	})
}
