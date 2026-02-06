package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_NoFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Prompt != "" {
		t.Errorf("expected empty prompt, got %q", cfg.Prompt)
	}
	if cfg.Command != "" {
		t.Errorf("expected empty command, got %q", cfg.Command)
	}
}

func TestLoadConfig_WithPrompt(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, ".walterwolf"), []byte(`prompt = "Check for security vulnerabilities only"`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Prompt != "Check for security vulnerabilities only" {
		t.Errorf("unexpected prompt: %q", cfg.Prompt)
	}
	if cfg.Command != "" {
		t.Errorf("expected empty command, got %q", cfg.Command)
	}
}

func TestLoadConfig_WithCommand(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, ".walterwolf"), []byte(`command = "golangci-lint run --out-format json"`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Command != "golangci-lint run --out-format json" {
		t.Errorf("unexpected command: %q", cfg.Command)
	}
}

func TestLoadConfig_WithBoth(t *testing.T) {
	dir := t.TempDir()
	content := `prompt = "custom prompt"
command = "custom command"`
	err := os.WriteFile(filepath.Join(dir, ".walterwolf"), []byte(content), 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Prompt != "custom prompt" {
		t.Errorf("unexpected prompt: %q", cfg.Prompt)
	}
	if cfg.Command != "custom command" {
		t.Errorf("unexpected command: %q", cfg.Command)
	}
}

func TestLoadConfig_InvalidTOML(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, ".walterwolf"), []byte(`[invalid toml ===`), 0644)
	if err != nil {
		t.Fatal(err)
	}

	_, err = LoadConfig(dir)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
