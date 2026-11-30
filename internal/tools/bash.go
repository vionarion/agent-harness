package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/vionarion/agent-harness/internal/permissions"
	"github.com/vionarion/agent-harness/internal/provider"
)

// Bash runs a shell command with its working directory set to Root and a
// timeout. It is not a sandbox: it only confines where the command starts,
// not what it can reach (e.g. absolute paths, network). Only use it with a
// model and workspace you trust.
//
// Every command is checked against Policy before it runs: denied commands
// are refused outright, allowed ones run immediately, anything else is
// passed to Confirm (nil Confirm declines by default).
type Bash struct {
	Root    string
	Timeout time.Duration
	Policy  permissions.Policy
	Confirm permissions.Confirmer
}

func (t *Bash) Spec() provider.Tool {
	return provider.Tool{
		Name:        "bash",
		Description: "Run a shell command in the workspace root and return its combined stdout/stderr. Has a timeout; not a sandbox.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {"command": {"type": "string"}},
			"required": ["command"]
		}`),
	}
}

func (t *Bash) Run(ctx context.Context, input json.RawMessage) (string, bool) {
	var args struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		return fmt.Sprintf("invalid input: %v", err), true
	}

	if err := permissions.Check(t.Policy, t.Confirm, args.Command); err != nil {
		return err.Error(), true
	}

	timeout := t.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	root, err := filepath.Abs(t.Root)
	if err != nil {
		return fmt.Sprintf("resolving workspace root: %v", err), true
	}

	cmd := exec.CommandContext(runCtx, "sh", "-c", args.Command)
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err = cmd.Run()
	output := out.String()
	const maxOutput = 20000
	if len(output) > maxOutput {
		output = output[:maxOutput] + "\n...(truncated)"
	}

	if runCtx.Err() == context.DeadlineExceeded {
		return output + fmt.Sprintf("\ncommand timed out after %s", timeout), true
	}
	if err != nil {
		return output + fmt.Sprintf("\ncommand failed: %v", err), true
	}
	return output, false
}
