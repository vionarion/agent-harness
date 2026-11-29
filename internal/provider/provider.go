// Package provider defines the model-provider interface the agent loop
// talks to, independent of any one vendor's API shape.
package provider

import (
	"context"
	"encoding/json"
)

// Role identifies who authored a message.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// BlockType identifies the kind of content inside a Block.
type BlockType string

const (
	BlockText       BlockType = "text"
	BlockToolUse    BlockType = "tool_use"
	BlockToolResult BlockType = "tool_result"
)

// Block is one piece of message content: plain text, a tool call the model
// wants to make, or the result of a tool call fed back to the model.
type Block struct {
	Type BlockType

	Text string // for BlockText

	ToolUseID string          // for BlockToolUse and BlockToolResult
	ToolName  string          // for BlockToolUse
	ToolInput json.RawMessage // for BlockToolUse

	ToolResultContent string // for BlockToolResult
	ToolResultIsError bool   // for BlockToolResult
}

// Message is one turn in the conversation.
type Message struct {
	Role    Role
	Content []Block
}

// Tool describes a tool the model is allowed to call.
type Tool struct {
	Name        string
	Description string
	InputSchema json.RawMessage // JSON Schema for the tool's input object
}

// Request is one call to the provider: the full conversation so far plus
// the tools available to the model.
type Request struct {
	Model     string
	System    string
	Messages  []Message
	Tools     []Tool
	MaxTokens int
}

// StopReason explains why the provider stopped generating.
type StopReason string

const (
	StopEndTurn   StopReason = "end_turn"
	StopToolUse   StopReason = "tool_use"
	StopMaxTokens StopReason = "max_tokens"
	StopOther     StopReason = "other"
)

// Response is the provider's completed turn.
type Response struct {
	Message    Message
	StopReason StopReason
}

// OnTextDelta is called with incremental text as it streams in; it may be
// nil if the caller doesn't need live output.
type OnTextDelta func(delta string)

// Provider sends one conversational turn to a model and returns its full
// response, optionally streaming text deltas as they arrive.
type Provider interface {
	Send(ctx context.Context, req Request, onText OnTextDelta) (Response, error)
}
