package main

import (
	"encoding/json"
	"fmt"
)

const (
	LevelCritical = "critical"
	LevelSerious  = "serious"
	LevelMinor    = "minor"
	LevelInfo     = "info"
)

type Issue struct {
	Level       string `json:"level"`
	File        string `json:"file"`
	Line        int    `json:"line,omitempty"`
	Description string `json:"description"`
}

type ReviewResult struct {
	Issues  []Issue `json:"issues"`
	Summary string  `json:"summary"`
}

// ClaudeEnvelope is the outer JSON returned by `claude -p --output-format json --json-schema`.
type ClaudeEnvelope struct {
	Type             string          `json:"type"`
	Subtype          string          `json:"subtype"`
	IsError          bool            `json:"is_error"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
}

func ParseClaudeReviewOutput(data []byte) (*ReviewResult, error) {
	var envelope ClaudeEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("parsing claude envelope: %w", err)
	}
	if envelope.IsError {
		return nil, fmt.Errorf("claude returned error: %s", envelope.Result)
	}
	if len(envelope.StructuredOutput) == 0 || string(envelope.StructuredOutput) == "null" {
		return nil, fmt.Errorf("claude response has no structured_output field")
	}

	var result ReviewResult
	if err := json.Unmarshal(envelope.StructuredOutput, &result); err != nil {
		return nil, fmt.Errorf("parsing structured_output: %w", err)
	}
	return &result, nil
}

func ParseCommandReviewOutput(data []byte) (*ReviewResult, error) {
	var result ReviewResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("parsing command output: %w", err)
	}
	return &result, nil
}

// IsClean returns true if there are no critical or serious issues.
func (r *ReviewResult) IsClean() bool {
	for _, issue := range r.Issues {
		if issue.Level == LevelCritical || issue.Level == LevelSerious {
			return false
		}
	}
	return true
}

// CountByLevel returns a map of level -> count.
func (r *ReviewResult) CountByLevel() map[string]int {
	counts := make(map[string]int)
	for _, issue := range r.Issues {
		counts[issue.Level]++
	}
	return counts
}

// CriticalAndSerious returns only the critical and serious issues.
func (r *ReviewResult) CriticalAndSerious() []Issue {
	var result []Issue
	for _, issue := range r.Issues {
		if issue.Level == LevelCritical || issue.Level == LevelSerious {
			result = append(result, issue)
		}
	}
	return result
}
