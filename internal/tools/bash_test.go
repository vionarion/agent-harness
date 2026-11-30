package tools

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/vionarion/agent-harness/internal/permissions"
)

func TestBash_RunsCommand(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 5 * time.Second, Confirm: permissions.AlwaysAllow()}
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
	b := &Bash{Root: root, Timeout: 100 * time.Millisecond, Confirm: permissions.AlwaysAllow()}
	out, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"sleep 2"}`))
	if !isErr {
		t.Errorf("expected timeout to be reported as an error, got %q", out)
	}
}

func TestBash_NonZeroExitIsError(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 5 * time.Second, Confirm: permissions.AlwaysAllow()}
	_, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"exit 1"}`))
	if !isErr {
		t.Error("expected non-zero exit to be reported as an error")
	}
}

func TestBash_DeniedByBuiltinDenyList(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 5 * time.Second, Confirm: permissions.AlwaysAllow()}
	_, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"rm -rf /"}`))
	if !isErr {
		t.Error("expected a built-in-deny-listed command to be refused even with AlwaysAllow confirm")
	}
}

func TestBash_AllowlistSkipsConfirm(t *testing.T) {
	root := t.TempDir()
	b := &Bash{
		Root:    root,
		Timeout: 5 * time.Second,
		Policy:  permissions.Policy{Allow: []string{"^echo "}},
	}
	out, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"echo hi"}`))
	if isErr {
		t.Fatalf("allowlisted command should run without a confirmer: %s", out)
	}
}

func TestBash_NoConfirmerDeclinesByDefault(t *testing.T) {
	root := t.TempDir()
	b := &Bash{Root: root, Timeout: 5 * time.Second}
	_, isErr := b.Run(context.Background(), json.RawMessage(`{"command":"echo hi"}`))
	if !isErr {
		t.Error("expected a command with no allowlist match and no confirmer to be refused")
	}
}
