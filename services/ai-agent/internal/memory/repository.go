package memory

import (
	"context"
)

type ConversationRecord struct {
	ID        string `json:"id" bson:"_id,omitempty"`
	SessionID string `json:"session_id" bson:"session_id"`
	UserMsg   string `json:"user_msg" bson:"user_msg"`
	AgentMsg  string `json:"agent_msg" bson:"agent_msg"`
	ToolUsed  string `json:"tool_used,omitempty" bson:"tool_used,omitempty"`
	ToolInput string `json:"tool_input,omitempty" bson:"tool_input,omitempty"`
	CreatedAt string `json:"created_at" bson:"created_at"`
}

type ToolExecutionRecord struct {
	ID         string `json:"id" bson:"_id,omitempty"`
	SessionID  string `json:"session_id" bson:"session_id"`
	ToolName   string `json:"tool_name" bson:"tool_name"`
	Input      string `json:"input" bson:"input"`
	Output     string `json:"output" bson:"output"`
	Success    bool   `json:"success" bson:"success"`
	ExecutedAt string `json:"executed_at" bson:"executed_at"`
}

type MemoryRepository interface {
	SaveConversation(ctx context.Context, record *ConversationRecord) error
	GetConversations(ctx context.Context, sessionID string, limit int) ([]*ConversationRecord, error)
	SaveToolExecution(ctx context.Context, record *ToolExecutionRecord) error
	GetToolExecutions(ctx context.Context, sessionID string, limit int) ([]*ToolExecutionRecord, error)
}
