package main

import "testing"

func TestConfigValidate(t *testing.T) {
	if err := (config{Model: "openai/gpt-5.6-sol"}).validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if err := (config{}).validate(); err == nil {
		t.Fatal("empty model accepted")
	}
	if err := (config{Model: "gpt-5.6-sol"}).validate(); err == nil {
		t.Fatal("model without provider accepted")
	}
	if err := (config{Model: "anthropic/claude"}).validate(); err == nil {
		t.Fatal("non-OpenAI model accepted")
	}
}
