package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

const ReviewJSONSchema = `{"type":"object","required":["issues","summary"],"properties":{"issues":{"type":"array","items":{"type":"object","required":["level","file","description"],"properties":{"level":{"type":"string","enum":["critical","serious","minor","info"]},"file":{"type":"string"},"line":{"type":"integer"},"description":{"type":"string"}}}},"summary":{"type":"string"}}}`

const SafetyConstraints = `SAFETY CONSTRAINTS - You MUST follow these rules:
- NEVER run git push --force or git push -f
- NEVER use --no-verify on any git command
- NEVER commit directly to main or master branches
- NEVER delete branches without explicit user permission
- Leave all changes uncommitted unless explicitly told otherwise`

const DefaultReviewPrompt = `Perform a thorough code review of all source files in the current working directory. Examine:

1. **Critical issues**: Security vulnerabilities, data loss risks, crashes, race conditions, authentication/authorization flaws
2. **Serious issues**: Logic errors, resource leaks, unhandled errors, broken functionality, performance problems that affect correctness
3. **Minor issues**: Code style inconsistencies, missing documentation, suboptimal patterns, minor performance improvements
4. **Info**: Suggestions, best practice recommendations, potential future improvements

For each issue found, report the severity level, the file path, the line number (if applicable), and a clear description of the problem and how to fix it.

If the code is clean and has no issues, return an empty issues array with a summary confirming the code is clean.`

// ClaudeCLIPath is the path to the claude CLI binary, resolved via PATH.
var ClaudeCLIPath = "claude"

type Executor interface {
	Review(ctx context.Context, dir string, prompt string) (*ReviewResult, error)
	Fix(ctx context.Context, dir string, issues []Issue) error
}

// ClaudeExecutor calls claude CLI for both review and fix.
type ClaudeExecutor struct{}

func (e *ClaudeExecutor) Review(ctx context.Context, dir string, prompt string) (*ReviewResult, error) {
	cmd := exec.CommandContext(ctx, ClaudeCLIPath, "-p",
		"--output-format", "json",
		"--json-schema", ReviewJSONSchema,
		"--append-system-prompt", SafetyConstraints,
		"--dangerously-skip-permissions",
		prompt,
	)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("running claude review: %w", err)
	}
	return ParseClaudeReviewOutput(output)
}

func (e *ClaudeExecutor) Fix(ctx context.Context, dir string, issues []Issue) error {
	issuesJSON, err := json.Marshal(issues)
	if err != nil {
		return fmt.Errorf("marshaling issues: %w", err)
	}
	prompt := fmt.Sprintf(
		"Fix the following code review issues. Leave all changes uncommitted. "+
			"Do not commit anything. Here are the issues:\n\n%s",
		string(issuesJSON),
	)
	cmd := exec.CommandContext(ctx, ClaudeCLIPath, "-p",
		"--append-system-prompt", SafetyConstraints,
		"--dangerously-skip-permissions",
		prompt,
	)
	cmd.Dir = dir
	_, err = cmd.Output()
	if err != nil {
		return fmt.Errorf("running claude fix: %w", err)
	}
	return nil
}

// CommandExecutor runs a shell command for review, delegates fix to Claude.
type CommandExecutor struct {
	Command string
}

func (e *CommandExecutor) Review(ctx context.Context, dir string, prompt string) (*ReviewResult, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", e.Command)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("running review command: %w", err)
	}
	return ParseCommandReviewOutput(output)
}

func (e *CommandExecutor) Fix(ctx context.Context, dir string, issues []Issue) error {
	claude := &ClaudeExecutor{}
	return claude.Fix(ctx, dir, issues)
}

func NewExecutor(cfg Config) Executor {
	if cfg.Command != "" {
		return &CommandExecutor{Command: cfg.Command}
	}
	return &ClaudeExecutor{}
}

func ReviewPrompt(cfg Config) string {
	if cfg.Prompt != "" {
		return cfg.Prompt
	}
	return DefaultReviewPrompt
}
