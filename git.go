package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const maxDiffBytes = 100 * 1024

type repositoryContext struct {
	Diff           string
	Stat           string
	RecentSubjects string
}

func inspectRepository() (repositoryContext, error) {
	if _, err := runGit("rev-parse", "--show-toplevel"); err != nil {
		return repositoryContext{}, errors.New("not inside a Git repository")
	}

	diff, err := runGit("diff", "--cached", "--no-ext-diff", "--no-color", "--unified=3")
	if err != nil {
		return repositoryContext{}, fmt.Errorf("read staged diff: %w", err)
	}
	if strings.TrimSpace(diff) == "" {
		return repositoryContext{}, errors.New("no staged changes; stage files with `git add` first")
	}
	if len(diff) > maxDiffBytes {
		return repositoryContext{}, fmt.Errorf("staged diff is %d KiB; limit is %d KiB, so split the commit or reduce the staged changes", len(diff)/1024, maxDiffBytes/1024)
	}

	stat, err := runGit("diff", "--cached", "--stat", "--no-ext-diff")
	if err != nil {
		return repositoryContext{}, fmt.Errorf("read staged diff summary: %w", err)
	}
	recent, _ := runGit("log", "-5", "--pretty=format:%s")
	return repositoryContext{Diff: diff, Stat: stat, RecentSubjects: recent}, nil
}

func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = err.Error()
		}
		return "", errors.New(message)
	}
	return strings.TrimSpace(string(output)), nil
}

func commit(message string, in *os.File, out, errOut io.Writer) error {
	cmd := exec.Command("git", "commit", "-m", message)
	cmd.Stdin = in
	cmd.Stdout = out
	cmd.Stderr = errOut
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}
	return nil
}
