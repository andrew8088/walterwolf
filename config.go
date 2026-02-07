package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

const configFileName = ".walterwolf"

type Config struct {
	Prompt  string `toml:"prompt"`
	Command string `toml:"command"`
}

func LoadConfig(dir string) (Config, error) {
	var cfg Config
	path := filepath.Join(dir, configFileName)

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.Command != "" && cfg.Prompt != "" {
		fmt.Fprintf(os.Stderr, "Warning: both 'command' and 'prompt' are set in %s; 'prompt' is ignored for review when 'command' is set (it is still used for the fix step)\n", configFileName)
	}
	return cfg, nil
}
