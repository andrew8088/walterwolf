package main

import (
	"testing"
)

func TestParseClaudeReviewOutput_Success(t *testing.T) {
	input := []byte(`{
		"type": "result",
		"subtype": "success",
		"is_error": false,
		"result": "",
		"structured_output": {
			"issues": [
				{"level": "critical", "file": "main.go", "line": 10, "description": "SQL injection"},
				{"level": "minor", "file": "utils.go", "description": "unused import"}
			],
			"summary": "found issues"
		}
	}`)

	result, err := ParseClaudeReviewOutput(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(result.Issues))
	}
	if result.Issues[0].Level != "critical" {
		t.Errorf("expected critical, got %s", result.Issues[0].Level)
	}
	if result.Issues[0].File != "main.go" {
		t.Errorf("expected main.go, got %s", result.Issues[0].File)
	}
	if result.Issues[0].Line != 10 {
		t.Errorf("expected line 10, got %d", result.Issues[0].Line)
	}
	if result.Issues[0].Description != "SQL injection" {
		t.Errorf("expected SQL injection, got %s", result.Issues[0].Description)
	}
	if result.Issues[1].Line != 0 {
		t.Errorf("expected line 0, got %d", result.Issues[1].Line)
	}
	if result.Summary != "found issues" {
		t.Errorf("expected 'found issues', got %s", result.Summary)
	}
}

func TestParseClaudeReviewOutput_ErrorResponse(t *testing.T) {
	input := []byte(`{
		"type": "result",
		"subtype": "error",
		"is_error": true,
		"result": "something went wrong",
		"structured_output": null
	}`)

	_, err := ParseClaudeReviewOutput(input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestParseClaudeReviewOutput_MissingStructuredOutput(t *testing.T) {
	input := []byte(`{
		"type": "result",
		"subtype": "success",
		"is_error": false,
		"result": "some text"
	}`)

	_, err := ParseClaudeReviewOutput(input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestParseClaudeReviewOutput_InvalidJSON(t *testing.T) {
	_, err := ParseClaudeReviewOutput([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestParseCommandReviewOutput_Success(t *testing.T) {
	input := []byte(`{
		"issues": [
			{"level": "serious", "file": "db.go", "line": 5, "description": "resource leak"}
		],
		"summary": "one issue"
	}`)

	result, err := ParseCommandReviewOutput(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(result.Issues))
	}
	if result.Issues[0].Level != "serious" {
		t.Errorf("expected serious, got %s", result.Issues[0].Level)
	}
}

func TestParseCommandReviewOutput_InvalidJSON(t *testing.T) {
	_, err := ParseCommandReviewOutput([]byte(`not json`))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestIsClean(t *testing.T) {
	tests := []struct {
		name   string
		issues []Issue
		want   bool
	}{
		{"no issues", nil, true},
		{"empty issues", []Issue{}, true},
		{"info only", []Issue{{Level: LevelInfo, File: "a.go", Description: "ok"}}, true},
		{"minor only", []Issue{{Level: LevelMinor, File: "a.go", Description: "style"}}, true},
		{"info and minor", []Issue{
			{Level: LevelInfo, File: "a.go", Description: "ok"},
			{Level: LevelMinor, File: "b.go", Description: "style"},
		}, true},
		{"has critical", []Issue{{Level: LevelCritical, File: "a.go", Description: "bad"}}, false},
		{"has serious", []Issue{{Level: LevelSerious, File: "a.go", Description: "bad"}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &ReviewResult{Issues: tt.issues}
			if got := r.IsClean(); got != tt.want {
				t.Errorf("IsClean() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountByLevel(t *testing.T) {
	r := &ReviewResult{
		Issues: []Issue{
			{Level: LevelCritical, File: "a.go", Description: "a"},
			{Level: LevelCritical, File: "b.go", Description: "b"},
			{Level: LevelSerious, File: "c.go", Description: "c"},
			{Level: LevelMinor, File: "d.go", Description: "d"},
			{Level: LevelInfo, File: "e.go", Description: "e"},
			{Level: LevelInfo, File: "f.go", Description: "f"},
			{Level: LevelInfo, File: "g.go", Description: "g"},
		},
	}
	counts := r.CountByLevel()
	if counts[LevelCritical] != 2 {
		t.Errorf("critical: got %d, want 2", counts[LevelCritical])
	}
	if counts[LevelSerious] != 1 {
		t.Errorf("serious: got %d, want 1", counts[LevelSerious])
	}
	if counts[LevelMinor] != 1 {
		t.Errorf("minor: got %d, want 1", counts[LevelMinor])
	}
	if counts[LevelInfo] != 3 {
		t.Errorf("info: got %d, want 3", counts[LevelInfo])
	}
}

func TestCriticalAndSerious(t *testing.T) {
	r := &ReviewResult{
		Issues: []Issue{
			{Level: LevelCritical, File: "a.go", Description: "a"},
			{Level: LevelMinor, File: "b.go", Description: "b"},
			{Level: LevelSerious, File: "c.go", Description: "c"},
			{Level: LevelInfo, File: "d.go", Description: "d"},
		},
	}
	cs := r.CriticalAndSerious()
	if len(cs) != 2 {
		t.Fatalf("expected 2, got %d", len(cs))
	}
	if cs[0].Level != LevelCritical {
		t.Errorf("expected critical, got %s", cs[0].Level)
	}
	if cs[1].Level != LevelSerious {
		t.Errorf("expected serious, got %s", cs[1].Level)
	}
}
