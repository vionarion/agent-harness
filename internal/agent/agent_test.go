package agent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/vionarion/agent-harness/internal/provider"
)

// fakeProvider replays a scripted list of responses, one per call to Send.
type fakeProvider struct {
	responses []provider.Response
	calls     int
}

func (f *fakeProvider) Send(ctx context.Context, req provider.Request, onText provider.OnTextDelta) (provider.Response, error) {
	if f.calls >= len(f.responses) {
		panic("fakeProvider: ran out of scripted responses")
	}
	resp := f.responses[f.calls]
	f.calls++
	if onText != nil {
		for _, b := range resp.Message.Content {
			if b.Type == provider.BlockText {
				onText(b.Text)
			}
		}
	}
	return resp, nil
}

// echoTool returns whatever input it was given, as a record of having run.
type echoTool struct{ ran []string }

func (t *echoTool) Spec() provider.Tool {
	return provider.Tool{Name: "echo", Description: "echoes input", InputSchema: json.RawMessage(`{"type":"object"}`)}
}

func (t *echoTool) Run(ctx context.Context, input json.RawMessage) (string, bool) {
	t.ran = append(t.ran, string(input))
	return "echoed: " + string(input), false
}

func textResponse(text string, stop provider.StopReason) provider.Response {
	return provider.Response{
		Message:    provider.Message{Role: provider.RoleAssistant, Content: []provider.Block{{Type: provider.BlockText, Text: text}}},
		StopReason: stop,
	}
}

func TestStep_DirectAnswer(t *testing.T) {
	fp := &fakeProvider{responses: []provider.Response{
		textResponse("hi there", provider.StopEndTurn),
	}}
	a := New(fp, "test-model", nil, "be helpful", 5)

	got, err := a.Step(context.Background(), "hello", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hi there" {
		t.Errorf("got %q, want %q", got, "hi there")
	}
	if fp.calls != 1 {
		t.Errorf("provider called %d times, want 1", fp.calls)
	}
}

func TestStep_RunsToolThenAnswers(t *testing.T) {
	toolCall := provider.Response{
		Message: provider.Message{Role: provider.RoleAssistant, Content: []provider.Block{
			{Type: provider.BlockToolUse, ToolUseID: "t1", ToolName: "echo", ToolInput: json.RawMessage(`{"x":1}`)},
		}},
		StopReason: provider.StopToolUse,
	}
	fp := &fakeProvider{responses: []provider.Response{
		toolCall,
		textResponse("done", provider.StopEndTurn),
	}}
	tool := &echoTool{}
	a := New(fp, "test-model", []Tool{tool}, "", 5)

	got, err := a.Step(context.Background(), "use the tool", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "done" {
		t.Errorf("got %q, want %q", got, "done")
	}
	if len(tool.ran) != 1 || tool.ran[0] != `{"x":1}` {
		t.Errorf("tool ran = %v, want one call with {\"x\":1}", tool.ran)
	}

	// The tool result must have been fed back as a user turn before the
	// final provider call.
	last := a.history[len(a.history)-2]
	if last.Role != provider.RoleUser || len(last.Content) != 1 || last.Content[0].Type != provider.BlockToolResult {
		t.Fatalf("expected tool_result user turn, got %+v", last)
	}
}

func TestStep_UnknownToolReportsError(t *testing.T) {
	toolCall := provider.Response{
		Message: provider.Message{Role: provider.RoleAssistant, Content: []provider.Block{
			{Type: provider.BlockToolUse, ToolUseID: "t1", ToolName: "nope", ToolInput: json.RawMessage(`{}`)},
		}},
		StopReason: provider.StopToolUse,
	}
	fp := &fakeProvider{responses: []provider.Response{
		toolCall,
		textResponse("ok", provider.StopEndTurn),
	}}
	a := New(fp, "test-model", nil, "", 5)

	if _, err := a.Step(context.Background(), "go", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	last := a.history[len(a.history)-2]
	if !last.Content[0].ToolResultIsError {
		t.Errorf("expected tool_result to be marked as error for unknown tool")
	}
}

func TestStep_MaxStepsExceeded(t *testing.T) {
	toolCall := provider.Response{
		Message: provider.Message{Role: provider.RoleAssistant, Content: []provider.Block{
			{Type: provider.BlockToolUse, ToolUseID: "t1", ToolName: "echo", ToolInput: json.RawMessage(`{}`)},
		}},
		StopReason: provider.StopToolUse,
	}
	// Always wants another tool call, never finishes.
	fp := &fakeProvider{responses: []provider.Response{toolCall, toolCall, toolCall}}
	a := New(fp, "test-model", []Tool{&echoTool{}}, "", 3)

	_, err := a.Step(context.Background(), "loop forever", nil)
	if err != ErrMaxSteps {
		t.Fatalf("got err %v, want ErrMaxSteps", err)
	}
}

func TestStep_StreamsTextDeltas(t *testing.T) {
	fp := &fakeProvider{responses: []provider.Response{textResponse("abc", provider.StopEndTurn)}}
	a := New(fp, "test-model", nil, "", 5)

	var seen string
	_, err := a.Step(context.Background(), "hi", func(d string) { seen += d })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seen != "abc" {
		t.Errorf("streamed = %q, want %q", seen, "abc")
	}
}

func TestNew_DefaultsMaxSteps(t *testing.T) {
	a := New(&fakeProvider{}, "m", nil, "", 0)
	if a.MaxSteps != 20 {
		t.Errorf("MaxSteps = %d, want default 20", a.MaxSteps)
	}
}

func TestAgent_HistoryRoundTrip(t *testing.T) {
	fp := &fakeProvider{responses: []provider.Response{textResponse("hi", provider.StopEndTurn)}}
	a := New(fp, "m", nil, "", 5)
	if _, err := a.Step(context.Background(), "hello", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	saved := a.History()
	if len(saved) != 2 {
		t.Fatalf("History() len = %d, want 2", len(saved))
	}

	b := New(&fakeProvider{}, "m", nil, "", 5)
	b.SetHistory(saved)
	if len(b.History()) != 2 {
		t.Fatalf("after SetHistory, History() len = %d, want 2", len(b.History()))
	}
}
