// Command harness is a minimal AI agent: a REPL that sends user turns to a
// configurable model provider and lets the model call a small set of tools.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/vionarion/agent-harness/internal/agent"
	"github.com/vionarion/agent-harness/internal/config"
	"github.com/vionarion/agent-harness/internal/permissions"
	"github.com/vionarion/agent-harness/internal/provider"
	"github.com/vionarion/agent-harness/internal/tools"
)

const systemPrompt = "You are a careful coding and ops assistant running in a sandboxed workspace. " +
	"Use the available tools to inspect and modify files or run shell commands as needed."

func main() {
	configPath := flag.String("config", "harness.yaml", "path to YAML config file")
	yes := flag.Bool("yes", false, "skip permission prompts for bash/write/edit (the built-in deny-list still applies)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(1)
	}

	apiKey, err := cfg.APIKey()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(1)
	}

	client := provider.NewAnthropicClient(cfg.Provider.Endpoint, apiKey)
	root := cfg.Tools.WorkspaceRoot
	bashTimeout := time.Duration(cfg.Tools.BashTimeoutS) * time.Second

	// Shared with the REPL read loop below so a permission prompt and the
	// next "> " prompt read from the same buffer instead of two readers
	// racing over the same stdin file descriptor.
	stdin := bufio.NewReader(os.Stdin)

	policy := permissions.Policy{Allow: cfg.Permissions.Allow, Deny: cfg.Permissions.Deny}
	var confirm permissions.Confirmer
	if *yes {
		confirm = permissions.AlwaysAllow()
	} else {
		confirm = permissions.StdConfirmer(stdin, os.Stdout)
	}

	toolset := []agent.Tool{
		&tools.ReadFile{Root: root},
		&tools.WriteFile{Root: root, Policy: policy, Confirm: confirm},
		&tools.EditFile{Root: root, Policy: policy, Confirm: confirm},
		&tools.Bash{Root: root, Timeout: bashTimeout, Policy: policy, Confirm: confirm},
	}

	a := agent.New(client, cfg.Provider.Model, toolset, systemPrompt, cfg.Agent.MaxSteps)

	fmt.Printf("agent-harness ready: provider=%s model=%s workspace=%s\n",
		cfg.Provider.Name, cfg.Provider.Model, root)
	fmt.Println("type a message, or /exit to quit")

	for {
		fmt.Print("> ")
		line, err := stdin.ReadString(byte(10))
		line = strings.TrimSpace(line)
		if line == "/exit" {
			break
		}
		if line != "" {
			reply, stepErr := a.Step(context.Background(), line, func(delta string) {
				fmt.Print(delta)
			})
			if stepErr != nil {
				fmt.Fprintln(os.Stderr, "\nerror:", stepErr)
			} else if reply != "" {
				fmt.Println()
			}
		}
		if err != nil {
			if err != io.EOF {
				fmt.Fprintln(os.Stderr, "input error:", err)
			}
			break
		}
	}
}
