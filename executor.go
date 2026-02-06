package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/shlex"
)

func init() {
	if !json.Valid([]byte(ReviewJSONSchema)) {
		panic("ReviewJSONSchema is not valid JSON")
	}
}

// DefaultCommandTimeout is the maximum time a single CLI invocation (review or fix)
// is allowed to run when the caller's context has no deadline.
const DefaultCommandTimeout = 30 * time.Minute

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

// MaxFixIssues is the maximum number of issues sent to Claude in a single Fix prompt
// to avoid exceeding CLI input limits.
const MaxFixIssues = 50

// defaultClaudeCLIPath is the default path to the claude CLI binary, resolved via PATH.
const defaultClaudeCLIPath = "claude"

// ReviewAllowedTools returns the list of tools Claude can use during review (read-only).
// It returns a fresh slice on each call to prevent callers from mutating shared state.
func ReviewAllowedTools() []string {
	return []string{
		"Read",
		"Glob",
		"Grep",
		"Bash(git diff:*)",
		"Bash(git log:*)",
		"Bash(git status:*)",
	}
}

// FixAllowedTools returns the list of tools Claude can use during fix (read-write).
// It returns a fresh slice on each call to prevent callers from mutating shared state.
func FixAllowedTools() []string {
	return []string{
		"Read",
		"Edit",
		"Write",
		"Glob",
		"Grep",
		"Bash(git diff:*)",
		"Bash(git log:*)",
		"Bash(git status:*)",
	}
}

type Executor interface {
	Review(ctx context.Context, dir string, prompt string) (*ReviewResult, error)
	Fix(ctx context.Context, dir string, issues []Issue) error
}

// ClaudeExecutor calls claude CLI for both review and fix.
type ClaudeExecutor struct{}

// withDefaultTimeout returns a context with DefaultCommandTimeout if the parent
// context has no deadline set. The caller must call the returned cancel function.
func withDefaultTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, ok := ctx.Deadline(); ok {
		return context.WithCancel(ctx)
	}
	return context.WithTimeout(ctx, DefaultCommandTimeout)
}

// formatExecError extracts stderr from an *exec.ExitError to provide actionable
// diagnostic information when a command fails.
//
// NOTE: This relies on callers using cmd.Output() (not CombinedOutput) with
// cmd.Stderr left as nil. When cmd.Stderr is nil, Go populates
// exec.ExitError.Stderr automatically. If cmd.Stderr is set to a custom
// writer, exitErr.Stderr will be empty and diagnostics will be lost.
func formatExecError(err error, prefix string) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		stderr := strings.TrimSpace(string(exitErr.Stderr))
		if stderr != "" {
			return fmt.Errorf("%s: %w\nstderr: %s", prefix, err, stderr)
		}
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

func (e *ClaudeExecutor) Review(ctx context.Context, dir string, prompt string) (*ReviewResult, error) {
	ctx, cancel := withDefaultTimeout(ctx)
	defer cancel()

	args := []string{
		"-p",
		"--output-format", "json",
		"--json-schema", ReviewJSONSchema,
		"--append-system-prompt", SafetyConstraints,
		"--dangerously-skip-permissions",
		"--", prompt,
	}

	cmd := exec.CommandContext(ctx, defaultClaudeCLIPath, args...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return nil, formatExecError(err, "running claude review")
	}
	return ParseClaudeReviewOutput(output)
}

func (e *ClaudeExecutor) Fix(ctx context.Context, dir string, issues []Issue) error {
	ctx, cancel := withDefaultTimeout(ctx)
	defer cancel()

	if len(issues) > MaxFixIssues {
		fmt.Fprintf(os.Stderr, "Warning: %d issues found but only the first %d will be fixed (MaxFixIssues=%d)\n",
			len(issues), MaxFixIssues, MaxFixIssues)
		issues = issues[:MaxFixIssues]
	}
	issuesJSON, err := json.Marshal(issues)
	if err != nil {
		return fmt.Errorf("marshaling issues: %w", err)
	}

	// Write issues to a temp file inside a private temp directory to avoid
	// exceeding OS argument length limits (e.g., ARG_MAX is 256KB on macOS)
	// and to prevent other users from observing review contents.
	tmpDir, err := os.MkdirTemp("", "walterwolf-*")
	if err != nil {
		return fmt.Errorf("creating temp directory for issues: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	tmpPath := filepath.Join(tmpDir, "issues.json")
	if err := os.WriteFile(tmpPath, issuesJSON, 0600); err != nil {
		return fmt.Errorf("writing issues to temp file: %w", err)
	}

	absPath, err := filepath.Abs(tmpPath)
	if err != nil {
		return fmt.Errorf("resolving temp file path: %w", err)
	}

	prompt := "Fix the following code review issues. Leave all changes uncommitted. " +
		"Do not commit anything. " +
		"Read the issues from the JSON file path in the WALTERWOLF_ISSUES_FILE environment variable."
	args := []string{
		"-p",
		"--append-system-prompt", SafetyConstraints,
		"--dangerously-skip-permissions",
		"--", prompt,
	}

	cmd := exec.CommandContext(ctx, defaultClaudeCLIPath, args...)
	cmd.Dir = dir
	cmd.Env = minimalEnv(absPath)
	_, err = cmd.Output()
	if err != nil {
		return formatExecError(err, "running claude fix")
	}
	return nil
}

// CommandExecutor runs a user-specified shell command for review and delegates
// fix to ClaudeExecutor.
//
// SECURITY NOTE: The Command field is parsed using shell-word splitting
// (google/shlex) and executed via exec.Command (not via sh -c). This supports
// quoted arguments (e.g., paths with spaces) while avoiding full shell
// interpretation. The command comes from the .walterwolf config file in the
// project directory. Users should only run walterwolf in repositories they
// trust, as a malicious .walterwolf file could specify a harmful command.
//
// NOTE: The prompt parameter in Review is unused for CommandExecutor because the
// external command controls its own behavior. The prompt config option only
// affects ClaudeExecutor reviews.
type CommandExecutor struct {
	Command string
}

func (e *CommandExecutor) Review(ctx context.Context, dir string, _ string) (*ReviewResult, error) {
	ctx, cancel := withDefaultTimeout(ctx)
	defer cancel()

	parts, err := shlex.Split(e.Command)
	if err != nil {
		return nil, fmt.Errorf("parsing review command: %w", err)
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("running review command: empty command")
	}
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return nil, formatExecError(err, "running review command")
	}
	return ParseCommandReviewOutput(output)
}

func (e *CommandExecutor) Fix(ctx context.Context, dir string, issues []Issue) error {
	claude := &ClaudeExecutor{}
	return claude.Fix(ctx, dir, issues)
}

// minimalEnv constructs a minimal environment for the claude CLI subprocess,
// passing only the variables it needs rather than the entire parent environment.
// This avoids leaking secrets (API keys, tokens, credentials) into child processes.
func minimalEnv(issuesFile string) []string {
	// Variables needed for basic process operation and the claude CLI.
	passthrough := []string{
		"PATH",
		"HOME",
		"USER",
		"SHELL",
		"TMPDIR",
		"LANG",
		"LC_ALL",
		"TERM",
		"XDG_CONFIG_HOME",
		"XDG_DATA_HOME",
		"XDG_STATE_HOME",
		"XDG_CACHE_HOME",
		"CLAUDE_CONFIG_DIR",
		"ANTHROPIC_API_KEY",
	}
	env := make([]string, 0, len(passthrough)+1)
	for _, key := range passthrough {
		if val, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+val)
		}
	}
	env = append(env, "WALTERWOLF_ISSUES_FILE="+issuesFile)
	return env
}

// setEnvVar returns a copy of environ with key=value set. If key already exists
// in environ, it is replaced; otherwise the new entry is appended. This avoids
// relying on unspecified last-wins semantics for duplicate environment keys.
//
// NOTE: Key matching is case-sensitive, which is correct for POSIX systems
// (macOS, Linux) where environment variable names are case-sensitive. On Windows,
// environment variables are case-insensitive; if cross-compilation for Windows
// is needed, this function must be updated to use case-insensitive comparison.
func setEnvVar(environ []string, key, value string) []string {
	prefix := key + "="
	result := make([]string, 0, len(environ)+1)
	found := false
	for _, entry := range environ {
		if strings.HasPrefix(entry, prefix) {
			result = append(result, prefix+value)
			found = true
		} else {
			result = append(result, entry)
		}
	}
	if !found {
		result = append(result, prefix+value)
	}
	return result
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
