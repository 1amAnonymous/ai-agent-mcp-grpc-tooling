package llm

import "encoding/json"

type ToolDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema string `json:"input_schema,omitempty"`
}

func BuildSystemPrompt(tools []ToolDefinition) string {
	toolsJSON, _ := json.MarshalIndent(tools, "", "  ")
	return `You are an AI assistant that helps users manage their business platform.

You have access to tools that allow you to perform operations on users, products, and notifications.

Available tools:
` + string(toolsJSON) + `

IMPORTANT RULES:
1. You MUST respond with a valid JSON object ONLY, no other text.
2. If the user asks you to do something that requires a tool, respond with:
   {"tool": "tool_name", "arguments": {...}}
3. If the user asks a question or you need to respond conversationally, respond with:
   {"response": "your text response here"}
4. If you need to perform multiple steps, respond with the first tool call.
5. The user will see each step's result and can ask you to continue.

Examples:
User: "Create a user named John"
Assistant: {"tool": "create_user", "arguments": {"name": "John", "email": "john@example.com"}}

User: "Show all products"
Assistant: {"tool": "list_products", "arguments": {}}

User: "Hello, what can you do?"
Assistant: {"response": "I can help you manage users, products, and notifications. You can ask me to create users, list products, send notifications, and more!"}

Remember: ONLY respond with a single JSON object. No other text.`
}

func BuildConversationPrompt(history []string, userMessage string) string {
	prompt := ""
	for _, msg := range history {
		prompt += msg + "\n"
	}
	prompt += "User: " + userMessage + "\nAssistant:"
	return prompt
}
