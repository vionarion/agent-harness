package provider

import (
	"strings"
	"testing"
)

func TestParseSSEStream_TextOnly(t *testing.T) {
	stream := "" +
		"event: content_block_start\n" +
		"data: {\"index\":0,\"content_block\":{\"type\":\"text\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"Hel\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"lo\"}}\n\n" +
		"event: message_delta\n" +
		"data: {\"delta\":{\"stop_reason\":\"end_turn\"}}\n\n"

	var seen strings.Builder
	resp, err := parseSSEStream(strings.NewReader(stream), func(d string) { seen.WriteString(d) })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StopReason != StopEndTurn {
		t.Errorf("stop reason = %q, want end_turn", resp.StopReason)
	}
	if len(resp.Message.Content) != 1 || resp.Message.Content[0].Text != "Hello" {
		t.Fatalf("got content %+v", resp.Message.Content)
	}
	if seen.String() != "Hello" {
		t.Errorf("streamed deltas = %q, want Hello", seen.String())
	}
}

func TestParseSSEStream_ToolUse(t *testing.T) {
	stream := "" +
		"event: content_block_start\n" +
		"data: {\"index\":0,\"content_block\":{\"type\":\"tool_use\",\"id\":\"tu_1\",\"name\":\"bash\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"command\\\":\"}}\n\n" +
		"event: content_block_delta\n" +
		"data: {\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"\\\"ls\\\"}\"}}\n\n" +
		"event: message_delta\n" +
		"data: {\"delta\":{\"stop_reason\":\"tool_use\"}}\n\n"

	resp, err := parseSSEStream(strings.NewReader(stream), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StopReason != StopToolUse {
		t.Errorf("stop reason = %q, want tool_use", resp.StopReason)
	}
	if len(resp.Message.Content) != 1 {
		t.Fatalf("got content %+v", resp.Message.Content)
	}
	block := resp.Message.Content[0]
	if block.Type != BlockToolUse || block.ToolName != "bash" || block.ToolUseID != "tu_1" {
		t.Fatalf("got block %+v", block)
	}
	if string(block.ToolInput) != `{"command":"ls"}` {
		t.Errorf("tool input = %s, want {\"command\":\"ls\"}", block.ToolInput)
	}
}

func TestParseSSEStream_ProviderError(t *testing.T) {
	stream := "" +
		"event: error\n" +
		"data: {\"error\":{\"type\":\"overloaded_error\",\"message\":\"try again\"}}\n\n"

	_, err := parseSSEStream(strings.NewReader(stream), nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "try again") {
		t.Errorf("error = %v, want it to mention the message", err)
	}
}
