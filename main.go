package main

import (
	"context"
	"flag"
	"fmt"
	"os"
)

func main() {
	runOnce := flag.Bool("run-once", false, "Run exactly one iteration (review + fix), no confirmation pass")
	dryRun := flag.Bool("dry-run", false, "Review only, never fix")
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

	executor := NewExecutor(cfg)
	prompt := ReviewPrompt(cfg)
	w := os.Stdout

	PrintBanner(w)

	result := RunLoop(context.Background(), LoopOptions{
		Dir:      dir,
		Prompt:   prompt,
		Executor: executor,
		Output:   w,
		RunOnce:  *runOnce,
		DryRun:   *dryRun,
	})

	PrintDone(w)

	if result.Error != nil {
		os.Exit(1)
	}
	if !result.Clean {
		os.Exit(2)
	}
}
