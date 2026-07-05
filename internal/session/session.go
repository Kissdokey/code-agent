package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// NewSessionID returns an S2 session id: sess_<YYYYMMDDTHHMMSS>_<12 hex>.
func NewSessionID() (string, error) {
	ts := time.Now().UTC().Format("20060102T150405")
	var rnd [6]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", fmt.Errorf("generate session id: %w", err)
	}
	return fmt.Sprintf("sess_%s_%s", ts, hex.EncodeToString(rnd[:])), nil
}

// NewSession creates a session with a fresh S2 id.
func NewSession() (*Session, error) {
	id, err := NewSessionID()
	if err != nil {
		return nil, err
	}
	return &Session{
		ID:          id,
		Created:     time.Now().UTC(),
		MaxMessages: 0,
	}, nil
}

// Session holds ordered multi-turn conversation history.
type Session struct {
	ID          string
	Created     time.Time
	MaxMessages int // 0 = unlimited; truncation not implemented in P2
	messages    []Message
}

// Append adds a message to the history.
func (s *Session) Append(msg Message) {
	if msg.CreatedAt.IsZero() {
		msg.CreatedAt = time.Now().UTC()
	}
	s.messages = append(s.messages, msg)
}

// AppendUser appends a user message.
func (s *Session) AppendUser(content string) {
	s.Append(Message{Role: RoleUser, Content: content})
}

// AppendSystem appends a system message.
func (s *Session) AppendSystem(content string) {
	s.Append(Message{Role: RoleSystem, Content: content})
}

// AppendAssistant appends an assistant message.
func (s *Session) AppendAssistant(content string, toolCalls []ToolCall) {
	s.Append(Message{Role: RoleAssistant, Content: content, ToolCalls: toolCalls})
}

// AppendToolResult appends a tool execution result.
func (s *Session) AppendToolResult(toolCallID, name, content string) {
	s.Append(Message{
		Role:       RoleTool,
		ToolCallID: toolCallID,
		ToolName:   name,
		Content:    content,
	})
}

// AppendError appends a runtime error into history.
func (s *Session) AppendError(content string) {
	s.Append(Message{Role: RoleError, Content: content})
}

// AppendPermissionDenied appends a user permission rejection.
func (s *Session) AppendPermissionDenied(toolName, content string) {
	s.Append(Message{Role: RolePermissionDenied, ToolName: toolName, Content: content})
}

// Messages returns a copy of all messages in order.
func (s *Session) Messages() []Message {
	out := make([]Message, len(s.messages))
	for i, m := range s.messages {
		out[i] = m.Clone()
	}
	return out
}

// ForProvider returns messages suitable as LLM context.
// error and permission_denied are mapped to user-role text so OpenAI-compatible APIs accept them.
func (s *Session) ForProvider() []Message {
	raw := s.Messages()
	out := make([]Message, 0, len(raw))
	for _, m := range raw {
		switch m.Role {
		case RoleError:
			out = append(out, Message{
				Role:      RoleUser,
				Content:   "[error] " + m.Content,
				CreatedAt: m.CreatedAt,
			})
		case RolePermissionDenied:
			prefix := "[permission_denied]"
			if m.ToolName != "" {
				prefix = fmt.Sprintf("[permission_denied:%s]", m.ToolName)
			}
			out = append(out, Message{
				Role:      RoleUser,
				Content:   prefix + " " + m.Content,
				CreatedAt: m.CreatedAt,
			})
		default:
			out = append(out, m)
		}
	}
	return out
}

// Len returns the number of messages.
func (s *Session) Len() int {
	return len(s.messages)
}

// Clear removes all messages but keeps session id and metadata.
func (s *Session) Clear() {
	s.messages = nil
}

// ClearNonSystem removes all messages except system role (for /clear).
func (s *Session) ClearNonSystem() {
	kept := s.messages[:0]
	for _, m := range s.messages {
		if m.Role == RoleSystem {
			kept = append(kept, m)
		}
	}
	s.messages = kept
}

// Last returns the most recent message, if any.
func (s *Session) Last() (Message, bool) {
	if len(s.messages) == 0 {
		return Message{}, false
	}
	return s.messages[len(s.messages)-1].Clone(), true
}
