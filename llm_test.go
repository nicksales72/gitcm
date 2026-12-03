package main

import (
	"strings"
	"testing"
)

func TestCleanMessage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain", in: "  Fix use-after-free\n", want: "Fix use-after-free"},
		{name: "fenced", in: "```text\nFix use-after-free\n```", want: "Fix use-after-free"},
		{name: "body", in: "Fix ownership\n\nRetain the object before dispatch.", want: "Fix ownership\n\nRetain the object before dispatch."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cleanMessage(tt.in)
			if err != nil {
				t.Fatalf("cleanMessage() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("cleanMessage() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCleanMessageRejectsInvalidOutput(t *testing.T) {
	for _, value := range []string{"", " \n ", "invalid\x00message"} {
		if _, err := cleanMessage(value); err == nil {
			t.Fatalf("cleanMessage(%q) unexpectedly succeeded", value)
		}
	}
}

func TestBuildPrompt(t *testing.T) {
	prompt := buildPrompt(repositoryContext{
		Diff: "diff --git a/x.c b/x.c",
		Stat: "x.c | 1 +",
	})
	for _, value := range []string{"Do not use tools", "x.c | 1 +", "(no previous commits)", "<diff>\ndiff --git a/x.c b/x.c\n</diff>"} {
		if !strings.Contains(prompt, value) {
			t.Errorf("prompt does not contain %q", value)
		}
	}
}

func TestParseOpenCodeOutput(t *testing.T) {
	output := strings.Join([]string{
		`{"type":"step_start","part":{"type":"step-start"}}`,
		`{"type":"text","part":{"type":"text","text":"Fix object "}}`,
		`{"type":"text","part":{"type":"text","text":"lifetime"}}`,
		`{"type":"step_finish","part":{"type":"step-finish"}}`,
	}, "\n")
	message, err := parseOpenCodeOutput(output)
	if err != nil {
		t.Fatalf("parseOpenCodeOutput() error = %v", err)
	}
	if message != "Fix object lifetime" {
		t.Fatalf("message = %q", message)
	}
}

func TestParseOpenCodeError(t *testing.T) {
	output := `{"type":"error","error":{"data":{"message":"model is not supported"}}}`
	_, err := parseOpenCodeOutput(output)
	if err == nil || !strings.Contains(err.Error(), "model is not supported") {
		t.Fatalf("parseOpenCodeOutput() error = %v", err)
	}
}

func TestParseOpenCodeOutputRejectsInvalidJSON(t *testing.T) {
	if _, err := parseOpenCodeOutput("not json"); err == nil {
		t.Fatal("invalid JSON accepted")
	}
}
