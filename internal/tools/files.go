package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/vionarion/agent-harness/internal/permissions"
	"github.com/vionarion/agent-harness/internal/provider"
)

// ReadFile reads a file's contents, relative to Root.
type ReadFile struct{ Root string }

func (t *ReadFile) Spec() provider.Tool {
	return provider.Tool{
		Name:        "read_file",
		Description: "Read the contents of a text file, given a path relative to the workspace root.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {"path": {"type": "string"}},
			"required": ["path"]
		}`),
	}
}

func (t *ReadFile) Run(ctx context.Context, input json.RawMessage) (string, bool) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return fmt.Sprintf("invalid input: %v", err), true
	}
	full, err := resolvePath(t.Root, args.Path)
	if err != nil {
		return err.Error(), true
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return fmt.Sprintf("read failed: %v", err), true
	}
	return string(data), false
}

// WriteFile writes (overwriting) a file's full contents, relative to Root.
// The write is checked against Policy/Confirm before it happens, the same
// as Bash.
type WriteFile struct {
	Root    string
	Policy  permissions.Policy
	Confirm permissions.Confirmer
}

func (t *WriteFile) Spec() provider.Tool {
	return provider.Tool{
		Name:        "write_file",
		Description: "Write (overwrite) a text file's full contents, given a path relative to the workspace root. Creates parent directories as needed.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {"type": "string"},
				"content": {"type": "string"}
			},
			"required": ["path", "content"]
		}`),
	}
}

func (t *WriteFile) Run(ctx context.Context, input json.RawMessage) (string, bool) {
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return fmt.Sprintf("invalid input: %v", err), true
	}
	if err := permissions.Check(t.Policy, t.Confirm, "write_file: "+args.Path); err != nil {
		return err.Error(), true
	}
	full, err := resolvePath(t.Root, args.Path)
	if err != nil {
		return err.Error(), true
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return fmt.Sprintf("creating directories failed: %v", err), true
	}
	if err := os.WriteFile(full, []byte(args.Content), 0o644); err != nil {
		return fmt.Sprintf("write failed: %v", err), true
	}
	return fmt.Sprintf("wrote %d bytes to %s", len(args.Content), args.Path), false
}

// EditFile replaces one exact occurrence of old_text with new_text in a
// file, relative to Root. It fails if old_text is not found exactly once,
// so the model can't silently mangle unrelated matches. The edit is
// checked against Policy/Confirm before it happens, the same as Bash.
type EditFile struct {
	Root    string
	Policy  permissions.Policy
	Confirm permissions.Confirmer
}

func (t *EditFile) Spec() provider.Tool {
	return provider.Tool{
		Name:        "edit_file",
		Description: "Replace the first exact occurrence of old_text with new_text in a file, given a path relative to the workspace root. Fails if old_text is not found exactly once.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {"type": "string"},
				"old_text": {"type": "string"},
				"new_text": {"type": "string"}
			},
			"required": ["path", "old_text", "new_text"]
		}`),
	}
}

func (t *EditFile) Run(ctx context.Context, input json.RawMessage) (string, bool) {
	var args struct {
		Path    string `json:"path"`
		OldText string `json:"old_text"`
		NewText string `json:"new_text"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return fmt.Sprintf("invalid input: %v", err), true
	}
	if err := permissions.Check(t.Policy, t.Confirm, "edit_file: "+args.Path); err != nil {
		return err.Error(), true
	}
	full, err := resolvePath(t.Root, args.Path)
	if err != nil {
		return err.Error(), true
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return fmt.Sprintf("read failed: %v", err), true
	}
	content := string(data)
	count := strings.Count(content, args.OldText)
	if count != 1 {
		return fmt.Sprintf("old_text found %d times, want exactly 1", count), true
	}
	updated := strings.Replace(content, args.OldText, args.NewText, 1)
	if err := os.WriteFile(full, []byte(updated), 0o644); err != nil {
		return fmt.Sprintf("write failed: %v", err), true
	}
	return fmt.Sprintf("edited %s", args.Path), false
}
