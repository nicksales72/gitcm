package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type config struct {
	Model string `json:"model"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}
	return filepath.Join(dir, "gitcm", "config.json"), nil
}

func loadConfig() (config, error) {
	path, err := configPath()
	if err != nil {
		return config{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return config{}, nil
	}
	if err != nil {
		return config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return cfg, nil
}

func saveConfig(cfg config) (string, error) {
	path, err := configPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return "", fmt.Errorf("write config: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return "", fmt.Errorf("secure config permissions: %w", err)
	}
	return path, nil
}

func (cfg config) validate() error {
	if strings.TrimSpace(cfg.Model) == "" {
		return errors.New("model is not configured")
	}
	if !strings.HasPrefix(cfg.Model, "openai/") {
		return errors.New("model must use the openai/MODEL format")
	}
	return nil
}

func defaultModel() string {
	return "openai/gpt-5.6-sol"
}

func (c *cli) setup(args []string) error {
	fs := flag.NewFlagSet("gitcm setup", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	modelFlag := fs.String("model", defaultModel(), "OpenCode model in openai/MODEL format")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	model := strings.TrimSpace(*modelFlag)
	cfg := config{Model: model}
	if err := cfg.validate(); err != nil {
		return err
	}

	if _, err := exec.LookPath("opencode"); err != nil {
		return errors.New("OpenCode is not installed or is not in PATH")
	}
	authOutput, err := exec.Command("opencode", "auth", "list").CombinedOutput()
	if err != nil {
		return fmt.Errorf("check OpenCode authentication: %w", err)
	}
	if !strings.Contains(strings.ToLower(string(authOutput)), "openai") {
		return errors.New("OpenAI is not connected in OpenCode; run `opencode auth login`, select OpenAI, then retry")
	}

	path, err := saveConfig(cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Configured OpenCode model %s in %s\n", model, path)
	return nil
}
