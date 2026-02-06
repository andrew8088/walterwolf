package main

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

type mockExecutor struct {
	reviewResults []*ReviewResult
	reviewErrors  []error
	fixErrors     []error
	reviewCalls   int
	fixCalls      int
}

func (m *mockExecutor) Review(ctx context.Context, dir string, prompt string) (*ReviewResult, error) {
	i := m.reviewCalls
	m.reviewCalls++
	if i < len(m.reviewErrors) && m.reviewErrors[i] != nil {
		return nil, m.reviewErrors[i]
	}
	if i < len(m.reviewResults) {
		return m.reviewResults[i], nil
	}
	return &ReviewResult{Summary: "all clean"}, nil
}

func (m *mockExecutor) Fix(ctx context.Context, dir string, issues []Issue) error {
	i := m.fixCalls
	m.fixCalls++
	if i < len(m.fixErrors) && m.fixErrors[i] != nil {
		return m.fixErrors[i]
	}
	return nil
}

func cleanResult() *ReviewResult {
	return &ReviewResult{
		Issues:  []Issue{{Level: LevelInfo, File: "main.go", Description: "looks fine"}},
		Summary: "all clean",
	}
}

func dirtyResult() *ReviewResult {
	return &ReviewResult{
		Issues: []Issue{
			{Level: LevelCritical, File: "main.go", Line: 10, Description: "SQL injection"},
			{Level: LevelMinor, File: "utils.go", Description: "unused import"},
		},
		Summary: "found issues",
	}
}

func TestLoop_ImmediateCleanTwoPass(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{cleanResult(), cleanResult()},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
	})

	if !result.Clean {
		t.Error("expected clean result")
	}
	if result.Error != nil {
		t.Errorf("unexpected error: %v", result.Error)
	}
	if mock.reviewCalls != 2 {
		t.Errorf("expected 2 review calls, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 0 {
		t.Errorf("expected 0 fix calls, got %d", mock.fixCalls)
	}
	if result.TotalIterations != 2 {
		t.Errorf("expected 2 iterations, got %d", result.TotalIterations)
	}
}

func TestLoop_DirtyThenCleanThenClean(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{dirtyResult(), cleanResult(), cleanResult()},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
	})

	if !result.Clean {
		t.Error("expected clean result")
	}
	if mock.reviewCalls != 3 {
		t.Errorf("expected 3 review calls, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 1 {
		t.Errorf("expected 1 fix call, got %d", mock.fixCalls)
	}
	if result.TotalIterations != 3 {
		t.Errorf("expected 3 iterations, got %d", result.TotalIterations)
	}
}

func TestLoop_CleanThenDirtyResetsCounter(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{
			cleanResult(),  // iteration 1: clean, consecutiveClean=1
			dirtyResult(),  // iteration 2: dirty, resets counter, fix
			cleanResult(),  // iteration 3: clean, consecutiveClean=1
			cleanResult(),  // iteration 4: clean, consecutiveClean=2, done
		},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
	})

	if !result.Clean {
		t.Error("expected clean result")
	}
	if mock.reviewCalls != 4 {
		t.Errorf("expected 4 review calls, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 1 {
		t.Errorf("expected 1 fix call, got %d", mock.fixCalls)
	}
	if result.TotalIterations != 4 {
		t.Errorf("expected 4 iterations, got %d", result.TotalIterations)
	}
}

func TestLoop_ExhaustedIterationsReportOnly(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{
			dirtyResult(), // 1: dirty, fix
			dirtyResult(), // 2: dirty, fix
			dirtyResult(), // 3: dirty, fix
			dirtyResult(), // 4: dirty, fix
			dirtyResult(), // 5: dirty, fix
			dirtyResult(), // 6: report-only
		},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
	})

	if result.Clean {
		t.Error("expected dirty result")
	}
	if mock.reviewCalls != 6 {
		t.Errorf("expected 6 review calls, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 5 {
		t.Errorf("expected 5 fix calls, got %d", mock.fixCalls)
	}
	if result.TotalIterations != 6 {
		t.Errorf("expected 6 iterations, got %d", result.TotalIterations)
	}
}

func TestLoop_RunOnce_Dirty(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{dirtyResult()},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
		RunOnce:  true,
	})

	if result.Clean {
		t.Error("expected dirty result")
	}
	if mock.reviewCalls != 1 {
		t.Errorf("expected 1 review call, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 1 {
		t.Errorf("expected 1 fix call, got %d", mock.fixCalls)
	}
	if result.TotalIterations != 1 {
		t.Errorf("expected 1 iteration, got %d", result.TotalIterations)
	}
}

func TestLoop_RunOnce_Clean(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{cleanResult()},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
		RunOnce:  true,
	})

	if !result.Clean {
		t.Error("expected clean result")
	}
	if mock.reviewCalls != 1 {
		t.Errorf("expected 1 review call, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 0 {
		t.Errorf("expected 0 fix calls, got %d", mock.fixCalls)
	}
}

func TestLoop_DryRun(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{
			dirtyResult(), dirtyResult(), dirtyResult(),
			dirtyResult(), dirtyResult(), dirtyResult(),
		},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
		DryRun:   true,
	})

	if result.Clean {
		t.Error("expected dirty result")
	}
	if mock.reviewCalls != 6 {
		t.Errorf("expected 6 review calls, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 0 {
		t.Errorf("expected 0 fix calls, got %d", mock.fixCalls)
	}
}

func TestLoop_ReviewError(t *testing.T) {
	mock := &mockExecutor{
		reviewErrors: []error{errors.New("claude failed")},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
	})

	if result.Error == nil {
		t.Fatal("expected error, got nil")
	}
	if mock.reviewCalls != 1 {
		t.Errorf("expected 1 review call, got %d", mock.reviewCalls)
	}
}

func TestLoop_FixError(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{dirtyResult()},
		fixErrors:     []error{errors.New("fix failed")},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
	})

	if result.Error == nil {
		t.Fatal("expected error, got nil")
	}
	if mock.fixCalls != 1 {
		t.Errorf("expected 1 fix call, got %d", mock.fixCalls)
	}
}

func TestLoop_DryRunRunOnce(t *testing.T) {
	mock := &mockExecutor{
		reviewResults: []*ReviewResult{dirtyResult()},
	}
	var buf bytes.Buffer
	result := RunLoop(context.Background(), LoopOptions{
		Dir:      "/tmp",
		Prompt:   "review",
		Executor: mock,
		Output:   &buf,
		RunOnce:  true,
		DryRun:   true,
	})

	if result.Clean {
		t.Error("expected dirty result")
	}
	if mock.reviewCalls != 1 {
		t.Errorf("expected 1 review call, got %d", mock.reviewCalls)
	}
	if mock.fixCalls != 0 {
		t.Errorf("expected 0 fix calls, got %d", mock.fixCalls)
	}
}
