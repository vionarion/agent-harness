// Package agent implements the model/tool loop: ask the provider for a
// turn, run any tools it requests, feed the results back, repeat until the
// model is done or a step cap is hit.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/vionarion/agent-harness/internal/provider"
)

// Tool is something the agent loop can let the model invoke.
type Tool interface {
	// Spec describes the tool to the provider (name, description, input schema).
	Spec() provider.Tool
	// Run executes the tool with the model-supplied input and reports its
	// output plus whether that output represents an error.
	Run(ctx context.Context, input json.RawMessage) (output string, isError bool)
}

// ErrMaxSteps is returned when a turn exhausts its step budget without the
// model reaching a final answer.
var ErrMaxSteps = fmt.Errorf("agent: max steps reached without a final answer")

// Agent drives one conversation: it keeps the message history and runs the
// model/tool loop for each user turn.
type Agent struct {
	Provider provider.Provider
	Tools    []Tool
	System   string
	MaxSteps int

	model     string
	maxTokens int
	history   []provider.Message
}

// New builds an Agent ready to run turns against model.
func New(p provider.Provider, model string, tools []Tool, system string, maxSteps int) *Agent {
	if maxSteps <= 0 {
		maxSteps = 20
	}
	return &Agent{
		Provider: p,
		Tools:    tools,
		System:   system,
		MaxSteps: maxSteps,
		model:    model,
	}
}

// History returns the conversation so far, for saving to a session.
func (a *Agent) History() []provider.Message { return a.history }

// SetHistory replaces the conversation, for resuming a saved session.
func (a *Agent) SetHistory(h []provider.Message) { a.history = h }

func (a *Agent) toolByName(name string) Tool {
	for _, t := range a.Tools {
		if t.Spec().Name == name {
			return t
		}
	}
	return nil
}

func (a *Agent) toolSpecs() []provider.Tool {
	specs := make([]provider.Tool, 0, len(a.Tools))
	for _, t := range a.Tools {
		specs = append(specs, t.Spec())
	}
	return specs
}

// Step runs one user turn to completion: it sends userText, executes any
// tools the model asks for, and keeps going until the model stops asking
// for tools or MaxSteps is hit. It returns the model's final text reply.
func (a *Agent) Step(ctx context.Context, userText string, onText provider.OnTextDelta) (string, error) {
	a.history = append(a.history, provider.Message{
		Role:    provider.RoleUser,
		Content: []provider.Block{{Type: provider.BlockText, Text: userText}},
	})

	for step := 0; step < a.MaxSteps; step++ {
		resp, err := a.Provider.Send(ctx, provider.Request{
			Model:     a.model,
			System:    a.System,
			Messages:  a.history,
			Tools:     a.toolSpecs(),
			MaxTokens: a.maxTokens,
		}, onText)
		if err != nil {
			return "", fmt.Errorf("provider call failed: %w", err)
		}

		a.history = append(a.history, resp.Message)

		if resp.StopReason != provider.StopToolUse {
			return textOf(resp.Message), nil
		}

		results := a.runTools(ctx, resp.Message)
		a.history = append(a.history, provider.Message{Role: provider.RoleUser, Content: results})
	}

	return "", ErrMaxSteps
}

// runTools executes every tool_use block in msg and returns the matching
// tool_result blocks, in the same order.
func (a *Agent) runTools(ctx context.Context, msg provider.Message) []provider.Block {
	var results []provider.Block
	for _, block := range msg.Content {
		if block.Type != provider.BlockToolUse {
			continue
		}
		tool := a.toolByName(block.ToolName)
		if tool == nil {
			results = append(results, provider.Block{
				Type: provider.BlockToolResult, ToolUseID: block.ToolUseID,
				ToolResultContent: fmt.Sprintf("unknown tool %q", block.ToolName), ToolResultIsError: true,
			})
			continue
		}
		output, isError := tool.Run(ctx, block.ToolInput)
		results = append(results, provider.Block{
			Type: provider.BlockToolResult, ToolUseID: block.ToolUseID,
			ToolResultContent: output, ToolResultIsError: isError,
		})
	}
	return results
}

func textOf(msg provider.Message) string {
	var sb strings.Builder
	for _, b := range msg.Content {
		if b.Type == provider.BlockText {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}
