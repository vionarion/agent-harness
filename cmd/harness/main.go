// Command harness is a minimal AI agent: a REPL that sends user turns to a
// configurable model provider and lets the model call a small set of tools.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/vionarion/agent-harness/internal/config"
)

func main() {
	configPath := flag.String("config", "harness.yaml", "path to YAML config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		os.Exit(1)
	}

	fmt.Printf("agent-harness ready: provider=%s model=%s workspace=%s\n",
		cfg.Provider.Name, cfg.Provider.Model, cfg.Tools.WorkspaceRoot)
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
		// Wiring to the provider and agent loop lands in later commits.
		fmt.Println("(no provider wired yet)")
	}
}
