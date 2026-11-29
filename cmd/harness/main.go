// Command harness is a minimal AI agent: a REPL that sends user turns to a
// configurable model provider and lets the model call a small set of tools.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/vionarion/agent-harness/internal/agent"
	"github.com/vionarion/agent-harness/internal/config"
	"github.com/vionarion/agent-harness/internal/provider"
	"github.com/vionarion/agent-harness/internal/tools"
)

const systemPrompt = "You are a careful coding and ops assistant running in a sandboxed workspace. " +
	"Use the available tools to inspect and modify files or run shell commands as needed."

func main() {
	configPath := flag.String("config", "harness.yaml", "path to YAML config file")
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

	toolset := []agent.Tool{
		&tools.ReadFile{Root: root},
		&tools.WriteFile{Root: root},
		&tools.EditFile{Root: root},
		&tools.Bash{Root: root, Timeout: bashTimeout},
	}

	a := agent.New(client, cfg.Provider.Model, toolset, systemPrompt, cfg.Agent.MaxSteps)

	fmt.Printf("agent-harness ready: provider=%s model=%s workspace=%s\n",
		cfg.Provider.Name, cfg.Provider.Model, root)
	fmt.Println("type a message, or /exit to quit")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		if line == "/exit" {
			break
		}
		if line == "" {
			continue
		}

		reply, err := a.Step(context.Background(), line, func(delta string) {
			fmt.Print(delta)
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "\nerror:", err)
			continue
		}
		if reply != "" {
			fmt.Println()
		}
	}
}
