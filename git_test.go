package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectRepositoryReadsStagedChanges(t *testing.T) {
	dir := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	runTestGit(t, "init", "--quiet")
	path := filepath.Join(dir, "x.c")
	if err := os.WriteFile(path, []byte("int fixed = 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runTestGit(t, "add", "x.c")

	repo, err := inspectRepository()
	if err != nil {
		t.Fatalf("inspectRepository() error = %v", err)
	}
	if !strings.Contains(repo.Diff, "+int fixed = 1;") {
		t.Errorf("diff did not contain staged line:\n%s", repo.Diff)
	}
	if !strings.Contains(repo.Stat, "x.c") {
		t.Errorf("stat did not contain x.c: %s", repo.Stat)
	}
}

func TestInspectRepositoryRejectsUnstagedChanges(t *testing.T) {
	dir := t.TempDir()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })

	runTestGit(t, "init", "--quiet")
	if err := os.WriteFile(filepath.Join(dir, "x.c"), []byte("int unstaged;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := inspectRepository(); err == nil || !strings.Contains(err.Error(), "no staged changes") {
		t.Fatalf("inspectRepository() error = %v, want no staged changes", err)
	}
}

func runTestGit(t *testing.T, args ...string) {
	t.Helper()
	output, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, output)
	}
}
