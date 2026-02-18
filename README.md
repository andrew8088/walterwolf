# walterwolf

![walterwolf](ww.jpg)

Automated code review and fix tool powered by Claude CLI.

## Usage

```bash
walterwolf              # Full review+fix loop (up to 5 iterations)
walterwolf --dry-run    # Review only, no fixes
walterwolf --run-once   # Single review+fix pass
walterwolf --json       # NDJSON progress events
```

## Install

```bash
go install github.com/cainus/walterwolf@latest
```

## Configuration

Create a `.walterwolf` file (TOML) in your project root:

```toml
# Custom review prompt (optional)
prompt = "Focus on security vulnerabilities only"

# Use an external command for review instead of Claude (optional)
command = "golangci-lint run --out-format json"
```
