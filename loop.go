package main

import (
	"context"
	"io"
)

const (
	MaxIterations          = 5
	ConsecutiveCleanNeeded = 2
)

type LoopOptions struct {
	Dir      string
	Prompt   string
	Executor Executor
	Output   io.Writer
	RunOnce  bool
	DryRun   bool
}

type LoopResult struct {
	TotalIterations int
	FinalResult     *ReviewResult
	Clean           bool
	Error           error
}

func RunLoop(ctx context.Context, opts LoopOptions) LoopResult {
	w := opts.Output
	consecutiveClean := 0
	iteration := 0
	var lastResult *ReviewResult

	if opts.RunOnce {
		return runOnce(ctx, opts)
	}

	for iteration < MaxIterations {
		iteration++
		PrintIterationHeader(w, iteration, MaxIterations)
		PrintReviewStart(w)

		result, err := opts.Executor.Review(ctx, opts.Dir, opts.Prompt)
		if err != nil {
			PrintError(w, err.Error())
			return LoopResult{TotalIterations: iteration, Error: err}
		}
		lastResult = result

		PrintReviewResult(w, result)

		if result.IsClean() {
			consecutiveClean++
			if consecutiveClean >= ConsecutiveCleanNeeded {
				PrintCleanReview(w, true)
				return LoopResult{
					TotalIterations: iteration,
					FinalResult:     result,
					Clean:           true,
				}
			}
			PrintCleanReview(w, false)
			continue
		}

		// Dirty review: reset counter
		consecutiveClean = 0

		if opts.DryRun {
			PrintDryRunSkip(w)
			continue
		}

		// Fix critical and serious issues
		cs := result.CriticalAndSerious()
		PrintFixStart(w, len(cs))
		if err := opts.Executor.Fix(ctx, opts.Dir, cs); err != nil {
			PrintError(w, err.Error())
			return LoopResult{TotalIterations: iteration, Error: err}
		}
		PrintFixDone(w)
	}

	// Exhausted iterations: 6th report-only pass
	iteration++
	PrintIterationHeader(w, iteration, iteration)
	PrintReviewStart(w)

	result, err := opts.Executor.Review(ctx, opts.Dir, opts.Prompt)
	if err != nil {
		PrintError(w, err.Error())
		return LoopResult{TotalIterations: iteration, Error: err}
	}
	lastResult = result

	if result.IsClean() {
		PrintCleanReview(w, true)
		return LoopResult{
			TotalIterations: iteration,
			FinalResult:     result,
			Clean:           true,
		}
	}

	PrintReportOnly(w, result)
	return LoopResult{
		TotalIterations: iteration,
		FinalResult:     lastResult,
		Clean:           false,
	}
}

func runOnce(ctx context.Context, opts LoopOptions) LoopResult {
	w := opts.Output
	PrintIterationHeader(w, 1, 1)
	PrintReviewStart(w)

	result, err := opts.Executor.Review(ctx, opts.Dir, opts.Prompt)
	if err != nil {
		PrintError(w, err.Error())
		return LoopResult{TotalIterations: 1, Error: err}
	}

	PrintReviewResult(w, result)

	if result.IsClean() {
		PrintCleanReview(w, true)
		return LoopResult{
			TotalIterations: 1,
			FinalResult:     result,
			Clean:           true,
		}
	}

	if opts.DryRun {
		PrintDryRunSkip(w)
		return LoopResult{
			TotalIterations: 1,
			FinalResult:     result,
			Clean:           false,
		}
	}

	cs := result.CriticalAndSerious()
	PrintFixStart(w, len(cs))
	if err := opts.Executor.Fix(ctx, opts.Dir, cs); err != nil {
		PrintError(w, err.Error())
		return LoopResult{TotalIterations: 1, Error: err}
	}
	PrintFixDone(w)

	return LoopResult{
		TotalIterations: 1,
		FinalResult:     result,
		Clean:           false,
	}
}
