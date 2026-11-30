package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/vionarion/agent-harness/internal/permissions"
)

func TestWriteReadEditFile(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()

	write := &WriteFile{Root: root, Confirm: permissions.AlwaysAllow()}
	out, isErr := write.Run(ctx, json.RawMessage(`{"path":"notes/a.txt","content":"hello world"}`))
	if isErr {
		t.Fatalf("write_file reported error: %s", out)
	}

	read := &ReadFile{Root: root}
	out, isErr = read.Run(ctx, json.RawMessage(`{"path":"notes/a.txt"}`))
	if isErr || out != "hello world" {
		t.Fatalf("read_file = %q, isErr=%v", out, isErr)
	}

	edit := &EditFile{Root: root, Confirm: permissions.AlwaysAllow()}
	out, isErr = edit.Run(ctx, json.RawMessage(`{"path":"notes/a.txt","old_text":"world","new_text":"there"}`))
	if isErr {
		t.Fatalf("edit_file reported error: %s", out)
	}

	out, isErr = read.Run(ctx, json.RawMessage(`{"path":"notes/a.txt"}`))
	if isErr || out != "hello there" {
		t.Fatalf("read_file after edit = %q, isErr=%v", out, isErr)
	}
}

func TestEditFile_RequiresExactlyOneMatch(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "dup.txt"), []byte("x x"), 0o644); err != nil {
		t.Fatal(err)
	}
	edit := &EditFile{Root: root, Confirm: permissions.AlwaysAllow()}
	_, isErr := edit.Run(context.Background(), json.RawMessage(`{"path":"dup.txt","old_text":"x","new_text":"y"}`))
	if !isErr {
		t.Error("expected error for ambiguous old_text match")
	}
}

func TestFileTools_RejectEscapingWorkspace(t *testing.T) {
	root := t.TempDir()
	read := &ReadFile{Root: root}
	_, isErr := read.Run(context.Background(), json.RawMessage(`{"path":"../outside.txt"}`))
	if !isErr {
		t.Error("expected error for path escaping workspace root")
	}
}

func TestWriteFile_DeniedByPolicy(t *testing.T) {
	root := t.TempDir()
	write := &WriteFile{Root: root, Policy: permissions.Policy{Deny: []string{"secret"}}}
	_, isErr := write.Run(context.Background(), json.RawMessage(`{"path":"secret.txt","content":"x"}`))
	if !isErr {
		t.Error("expected write to a denied path to be refused")
	}
	if _, err := os.Stat(filepath.Join(root, "secret.txt")); !os.IsNotExist(err) {
		t.Error("denied write should not have touched the filesystem")
	}
}

func TestWriteFile_DeclinedByConfirm(t *testing.T) {
	root := t.TempDir()
	decline := func(string) bool { return false }
	write := &WriteFile{Root: root, Confirm: decline}
	_, isErr := write.Run(context.Background(), json.RawMessage(`{"path":"a.txt","content":"x"}`))
	if !isErr {
		t.Error("expected write declined by confirm to be refused")
	}
}
