package main

import (
	"errors"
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
	return cfg, nil
}
