package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// StreamLine represents a single NDJSON line from `claude -p --verbose --output-format stream-json`.
// Lines with Type "assistant" carry messages with tool_use content blocks.
// The final line with Type "result" contains the same fields as ClaudeEnvelope.
type StreamLine struct {
	Type    string          `json:"type"` // "system", "assistant", "user", "result"
	Message json.RawMessage `json:"message"`

	// result fields (same as ClaudeEnvelope):
	Subtype          string          `json:"subtype"`
	IsError          bool            `json:"is_error"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
}

// AssistantMessage is the parsed content of a StreamLine.Message for "assistant" lines.
type AssistantMessage struct {
	Content []ContentBlock `json:"content"`
}

// ContentBlock describes a content block within an assistant message.
type ContentBlock struct {
	Type string `json:"type"` // "tool_use", "text"
	Name string `json:"name"` // tool name for tool_use blocks (e.g., "Read", "Edit", "Grep")
}

// processReviewStream reads NDJSON from reader, prints tool names as progress
// to w, and returns the parsed ReviewResult from the final result line.
func processReviewStream(reader io.Reader, w io.Writer) (*ReviewResult, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024) // 10MB max line

	var resultLine *StreamLine

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var sl StreamLine
		if err := json.Unmarshal(line, &sl); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: skipping unparseable stream line: %s\n", string(line))
			continue
		}

		switch sl.Type {
		case "assistant":
			printToolProgress(sl.Message, w)
		case "result":
			resultLine = &sl
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading stream: %w", err)
	}

	if resultLine == nil {
		return nil, fmt.Errorf("stream ended without a result line")
	}

	if resultLine.IsError {
		return nil, fmt.Errorf("claude returned error: %s", resultLine.Result)
	}

	if len(resultLine.StructuredOutput) == 0 || string(resultLine.StructuredOutput) == "null" {
		return nil, fmt.Errorf("claude response has no structured_output field")
	}

	var result ReviewResult
	if err := json.Unmarshal(resultLine.StructuredOutput, &result); err != nil {
		return nil, fmt.Errorf("parsing structured_output: %w", err)
	}
	return &result, nil
}

// processFixStream reads NDJSON from reader, prints tool names as progress
// to w, and checks the final result line for errors.
func processFixStream(reader io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024) // 10MB max line

	var resultLine *StreamLine

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var sl StreamLine
		if err := json.Unmarshal(line, &sl); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: skipping unparseable stream line: %s\n", string(line))
			continue
		}

		switch sl.Type {
		case "assistant":
			printToolProgress(sl.Message, w)
		case "result":
			resultLine = &sl
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading stream: %w", err)
	}

	if resultLine == nil {
		return fmt.Errorf("stream ended without a result line")
	}

	if resultLine.IsError {
		return fmt.Errorf("claude returned error: %s", resultLine.Result)
	}

	return nil
}

// printToolProgress extracts tool_use blocks from assistant messages and prints
// the tool name indented under the current step.
func printToolProgress(messageJSON json.RawMessage, w io.Writer) {
	if len(messageJSON) == 0 {
		return
	}

	var msg AssistantMessage
	if err := json.Unmarshal(messageJSON, &msg); err != nil {
		return
	}

	for _, block := range msg.Content {
		if block.Type == "tool_use" && block.Name != "" {
			fmt.Fprintf(w, "    %s\n", block.Name)
		}
	}
}
