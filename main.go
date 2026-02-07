package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	runOnce := flag.Bool("run-once", false, "Run exactly one iteration (review + fix), no confirmation pass")
	dryRun := flag.Bool("dry-run", false, "Review only, never fix")
	jsonOutput := flag.Bool("json", false, "Output NDJSON progress events")
	flag.Parse()

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting working directory: %v\n", err)
		os.Exit(1)
	}

	cfg, err := LoadConfig(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	executor := NewExecutor(cfg, os.Stdout)
	prompt := ReviewPrompt(cfg)
	w := os.Stdout

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if !*jsonOutput {
		PrintBanner(w)
	}

	result := RunLoop(ctx, LoopOptions{
		Dir:      dir,
		Prompt:   prompt,
		Executor: executor,
		Output:   w,
		RunOnce:  *runOnce,
		DryRun:   *dryRun,
		JSON:     *jsonOutput,
	})

	if !*jsonOutput {
		PrintDone(w)
	}

	if result.Error != nil {
		os.Exit(1)
	}
	if !result.Clean {
		os.Exit(2)
	}
}
