package llm

const MaxHistoryLength = 20

type ConversationMemory struct {
	history []string
}

func NewConversationMemory() *ConversationMemory {
	return &ConversationMemory{
		history: make([]string, 0, MaxHistoryLength),
	}
}

func (m *ConversationMemory) Add(userMsg, assistantMsg string) {
	m.history = append(m.history, "User: "+userMsg)
	m.history = append(m.history, "Assistant: "+assistantMsg)
	m.trim()
}

func (m *ConversationMemory) GetHistory() []string {
	return m.history
}

func (m *ConversationMemory) Clear() {
	m.history = make([]string, 0, MaxHistoryLength)
}

func (m *ConversationMemory) trim() {
	if len(m.history) > MaxHistoryLength {
		m.history = m.history[len(m.history)-MaxHistoryLength:]
	}
}

func (m *ConversationMemory) GetContextSummary() string {
	result := ""
	for _, h := range m.history {
		result += h + "\n"
	}
	return result
}
