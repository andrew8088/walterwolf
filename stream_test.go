package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProcessReviewStream(t *testing.T) {
	ndjson := strings.Join([]string{
		`{"type":"system","subtype":"init","cwd":"/tmp"}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read"}]}}`,
		`{"type":"user","message":{"role":"user","content":[{"tool_use_id":"123","type":"tool_result","content":"file contents"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Grep"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"text","text":"analysis..."}]}}`,
		`{"type":"result","subtype":"success","is_error":false,"result":"done","structured_output":{"issues":[{"level":"critical","file":"main.go","description":"test issue"}],"summary":"found 1 issue"}}`,
	}, "\n")

	var buf bytes.Buffer
	result, err := processReviewStream(strings.NewReader(ndjson), &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(result.Issues))
	}
	if result.Issues[0].Level != "critical" {
		t.Errorf("expected critical, got %s", result.Issues[0].Level)
	}
	if result.Issues[0].File != "main.go" {
		t.Errorf("expected main.go, got %s", result.Issues[0].File)
	}
	if result.Summary != "found 1 issue" {
		t.Errorf("expected 'found 1 issue', got %q", result.Summary)
	}

	// Check progress output includes tool names
	output := buf.String()
	if !strings.Contains(output, "    Read\n") {
		t.Errorf("expected progress to contain '    Read', got %q", output)
	}
	if !strings.Contains(output, "    Grep\n") {
		t.Errorf("expected progress to contain '    Grep', got %q", output)
	}
}

func TestProcessReviewStream_Error(t *testing.T) {
	ndjson := `{"type":"result","subtype":"error","is_error":true,"result":"something went wrong","structured_output":null}`

	var buf bytes.Buffer
	_, err := processReviewStream(strings.NewReader(ndjson), &buf)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "something went wrong") {
		t.Errorf("expected error message to contain 'something went wrong', got %q", err.Error())
	}
}

func TestProcessReviewStream_NoResult(t *testing.T) {
	ndjson := `{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read"}]}}`

	var buf bytes.Buffer
	_, err := processReviewStream(strings.NewReader(ndjson), &buf)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "stream ended without a result line") {
		t.Errorf("expected 'stream ended without a result line', got %q", err.Error())
	}
}

func TestProcessFixStream(t *testing.T) {
	ndjson := strings.Join([]string{
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit"}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Write"}]}}`,
		`{"type":"result","subtype":"success","is_error":false,"result":"fixes applied"}`,
	}, "\n")

	var buf bytes.Buffer
	err := processFixStream(strings.NewReader(ndjson), &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "    Read\n") {
		t.Errorf("expected progress to contain '    Read', got %q", output)
	}
	if !strings.Contains(output, "    Edit\n") {
		t.Errorf("expected progress to contain '    Edit', got %q", output)
	}
	if !strings.Contains(output, "    Write\n") {
		t.Errorf("expected progress to contain '    Write', got %q", output)
	}
}

func TestProcessFixStream_Error(t *testing.T) {
	ndjson := `{"type":"result","subtype":"error","is_error":true,"result":"fix failed"}`

	var buf bytes.Buffer
	err := processFixStream(strings.NewReader(ndjson), &buf)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "fix failed") {
		t.Errorf("expected error message to contain 'fix failed', got %q", err.Error())
	}
}
