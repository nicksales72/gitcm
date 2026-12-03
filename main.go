package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

const version = "dev"

type cli struct {
	in     *os.File
	out    io.Writer
	errOut io.Writer
}

func main() {
	c := &cli{
		in:     os.Stdin,
		out:    os.Stdout,
		errOut: os.Stderr,
	}
	if err := c.run(os.Args[1:]); err != nil {
		fmt.Fprintf(c.errOut, "gitcm: %v\n", err)
		os.Exit(1)
	}
}

func (c *cli) run(args []string) error {
	if len(args) > 0 && args[0] == "setup" {
		return c.setup(args[1:])
	}

	fs := flag.NewFlagSet("gitcm", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	yes := fs.Bool("yes", false, "commit without asking for confirmation")
	fs.BoolVar(yes, "y", false, "commit without asking for confirmation")
	printOnly := fs.Bool("print", false, "print the generated message without committing")
	model := fs.String("model", "", "override the configured model")
	showVersion := fs.Bool("version", false, "print the version")
	fs.Usage = func() {
		fmt.Fprintln(c.errOut, "Usage: gitcm [--yes | --print] [--model openai/MODEL]")
		fmt.Fprintln(c.errOut, "       gitcm setup [--model openai/MODEL]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if *showVersion {
		fmt.Fprintln(c.out, version)
		return nil
	}
	if *yes && *printOnly {
		return errors.New("--yes and --print cannot be used together")
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if *model != "" {
		cfg.Model = *model
	}
	if err := cfg.validate(); err != nil {
		return fmt.Errorf("%w; run `gitcm setup`", err)
	}

	repo, err := inspectRepository()
	if err != nil {
		return err
	}
	prompt := buildPrompt(repo)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	message, err := generateMessage(ctx, cfg.Model, prompt)
	if err != nil {
		return err
	}
	message, err = cleanMessage(message)
	if err != nil {
		return err
	}

	if *printOnly {
		fmt.Fprintln(c.out, message)
		return nil
	}

	if !*yes {
		fmt.Fprintf(c.out, "\n%s\n\nCommit with this message? [Y/n/e] ", message)
		choice, err := readChoice(c.in)
		if err != nil {
			return err
		}
		switch choice {
		case "", "y", "yes":
		case "e", "edit":
			message, err = editMessage(message, c.in, c.out, c.errOut)
			if err != nil {
				return err
			}
		default:
			fmt.Fprintln(c.out, "Commit cancelled.")
			return nil
		}
	}

	return commit(message, c.in, c.out, c.errOut)
}

func readChoice(in io.Reader) (string, error) {
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read confirmation: %w", err)
	}
	if errors.Is(err, io.EOF) && line == "" {
		return "n", nil
	}
	return strings.ToLower(strings.TrimSpace(line)), nil
}

func editMessage(message string, in *os.File, out, errOut io.Writer) (string, error) {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		return "", errors.New("set $VISUAL or $EDITOR to edit the message")
	}

	f, err := os.CreateTemp("", "gitcm-commit-*.txt")
	if err != nil {
		return "", fmt.Errorf("create temporary message: %w", err)
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err := f.WriteString(message + "\n"); err != nil {
		f.Close()
		return "", fmt.Errorf("write temporary message: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("close temporary message: %w", err)
	}

	parts := strings.Fields(editor)
	if len(parts) == 0 {
		return "", errors.New("editor command is empty")
	}
	cmd := exec.Command(parts[0], append(parts[1:], name)...)
	cmd.Stdin = in
	cmd.Stdout = out
	cmd.Stderr = errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("run editor: %w", err)
	}

	edited, err := os.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("read edited message: %w", err)
	}
	return cleanMessage(string(edited))
}
