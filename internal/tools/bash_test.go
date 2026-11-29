package tools

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestBash_RunsCommand(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 5 * time.Second}
	out, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"echo hi"}`))
	if isErr {
		t.Fatalf("bash reported error: %s", out)
	}
	if out != "hi\n" {
		t.Errorf("output = %q, want %q", out, "hi\n")
	}
}

func TestBash_Timeout(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 100 * time.Millisecond}
	out, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"sleep 2"}`))
	if !isErr {
		t.Errorf("expected timeout to be reported as an error, got %q", out)
	}
}

func TestBash_NonZeroExitIsError(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 5 * time.Second}
	_, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"exit 1"}`))
	if !isErr {
		t.Error("expected non-zero exit to be reported as an error")
	}
}
