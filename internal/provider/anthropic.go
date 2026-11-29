package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AnthropicClient talks to any Anthropic Messages-API-compatible endpoint
// (the real Anthropic API, or a compatible one such as Z.ai's GLM endpoint)
// using server-sent-event streaming.
type AnthropicClient struct {
	Endpoint   string // base URL, e.g. https://api.anthropic.com or https://api.z.ai/api/anthropic
	APIKey     string
	HTTPClient *http.Client
}

// NewAnthropicClient builds a client with a sane default HTTP timeout.
func NewAnthropicClient(endpoint, apiKey string) *AnthropicClient {
	return &AnthropicClient{
		Endpoint:   strings.TrimRight(endpoint, "/"),
		APIKey:     apiKey,
		HTTPClient: &http.Client{Timeout: 120 * time.Second},
	}
}

// wire types for the Anthropic Messages API request body.

type wireContentBlock struct {
	Type string `json:"type"`

	Text string `json:"text,omitempty"`

	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`

	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   string `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

type wireMessage struct {
	Role    string             `json:"role"`
	Content []wireContentBlock `json:"content"`
}

type wireTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type wireRequest struct {
	Model     string        `json:"model"`
	System    string        `json:"system,omitempty"`
	Messages  []wireMessage `json:"messages"`
	Tools     []wireTool    `json:"tools,omitempty"`
	MaxTokens int           `json:"max_tokens"`
	Stream    bool          `json:"stream"`
}

func toWireMessages(msgs []Message) []wireMessage {
	out := make([]wireMessage, 0, len(msgs))
	for _, m := range msgs {
		wm := wireMessage{Role: string(m.Role)}
		for _, b := range m.Content {
			switch b.Type {
			case BlockText:
				wm.Content = append(wm.Content, wireContentBlock{Type: "text", Text: b.Text})
			case BlockToolUse:
				wm.Content = append(wm.Content, wireContentBlock{
					Type: "tool_use", ID: b.ToolUseID, Name: b.ToolName, Input: b.ToolInput,
				})
			case BlockToolResult:
				wm.Content = append(wm.Content, wireContentBlock{
					Type: "tool_result", ToolUseID: b.ToolUseID, Content: b.ToolResultContent, IsError: b.ToolResultIsError,
				})
			}
		}
		out = append(out, wm)
	}
	return out
}

// SSE event payloads we care about from the Messages streaming API.

type sseContentBlockStart struct {
	Index        int `json:"index"`
	ContentBlock struct {
		Type string `json:"type"`
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"content_block"`
}

type sseContentBlockDelta struct {
	Index int `json:"index"`
	Delta struct {
		Type        string `json:"type"`
		Text        string `json:"text"`
		PartialJSON string `json:"partial_json"`
	} `json:"delta"`
}

type sseMessageDelta struct {
	Delta struct {
		StopReason string `json:"stop_reason"`
	} `json:"delta"`
}

type sseErrorPayload struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// blockBuilder accumulates one content block across its start/delta/stop
// events, since tool-call JSON input arrives in fragments.
type blockBuilder struct {
	typ       string
	id        string
	name      string
	text      strings.Builder
	jsonInput strings.Builder
}

// Send implements Provider using the Messages API's streaming endpoint.
func (c *AnthropicClient) Send(ctx context.Context, req Request, onText OnTextDelta) (Response, error) {
	wireTools := make([]wireTool, 0, len(req.Tools))
	for _, t := range req.Tools {
		wireTools = append(wireTools, wireTool{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema})
	}
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 4096
	}
	body := wireRequest{
		Model:     req.Model,
		System:    req.System,
		Messages:  toWireMessages(req.Messages),
		Tools:     wireTools,
		MaxTokens: maxTokens,
		Stream:    true,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return Response{}, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint+"/v1/messages", bytes.NewReader(payload))
	if err != nil {
		return Response{}, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return Response{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		buf := new(bytes.Buffer)
		buf.ReadFrom(resp.Body)
		return Response{}, fmt.Errorf("provider returned status %d: %s", resp.StatusCode, buf.String())
	}

	return parseSSEStream(resp.Body, onText)
}

// parseSSEStream reads an Anthropic-style SSE body and reconstructs the
// final assistant Message plus stop reason.
func parseSSEStream(body io.Reader, onText OnTextDelta) (Response, error) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	var blocks []*blockBuilder
	stopReason := StopEndTurn

	var currentEvent string
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "event:"):
			currentEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" {
				continue
			}
			switch currentEvent {
			case "content_block_start":
				var ev sseContentBlockStart
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				for len(blocks) <= ev.Index {
					blocks = append(blocks, nil)
				}
				blocks[ev.Index] = &blockBuilder{typ: ev.ContentBlock.Type, id: ev.ContentBlock.ID, name: ev.ContentBlock.Name}
			case "content_block_delta":
				var ev sseContentBlockDelta
				if err := json.Unmarshal([]byte(data), &ev); err != nil {
					continue
				}
				if ev.Index >= len(blocks) || blocks[ev.Index] == nil {
					continue
				}
				bb := blocks[ev.Index]
				switch ev.Delta.Type {
				case "text_delta":
					bb.text.WriteString(ev.Delta.Text)
					if onText != nil && ev.Delta.Text != "" {
						onText(ev.Delta.Text)
					}
				case "input_json_delta":
					bb.jsonInput.WriteString(ev.Delta.PartialJSON)
				}
			case "message_delta":
				var ev sseMessageDelta
				if err := json.Unmarshal([]byte(data), &ev); err == nil && ev.Delta.StopReason != "" {
					stopReason = mapStopReason(ev.Delta.StopReason)
				}
			case "error":
				var ev sseErrorPayload
				if err := json.Unmarshal([]byte(data), &ev); err == nil {
					return Response{}, fmt.Errorf("provider error: %s: %s", ev.Error.Type, ev.Error.Message)
				}
				return Response{}, fmt.Errorf("provider error: %s", data)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return Response{}, fmt.Errorf("reading stream: %w", err)
	}

	msg := Message{Role: RoleAssistant}
	for _, bb := range blocks {
		if bb == nil {
			continue
		}
		switch bb.typ {
		case "text":
			msg.Content = append(msg.Content, Block{Type: BlockText, Text: bb.text.String()})
		case "tool_use":
			input := bb.jsonInput.String()
			if input == "" {
				input = "{}"
			}
			msg.Content = append(msg.Content, Block{
				Type: BlockToolUse, ToolUseID: bb.id, ToolName: bb.name, ToolInput: json.RawMessage(input),
			})
		}
	}

	return Response{Message: msg, StopReason: stopReason}, nil
}

func mapStopReason(s string) StopReason {
	switch s {
	case "end_turn", "stop_sequence":
		return StopEndTurn
	case "tool_use":
		return StopToolUse
	case "max_tokens":
		return StopMaxTokens
	default:
		return StopOther
	}
}
