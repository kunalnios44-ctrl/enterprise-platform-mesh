package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validConfigJSON = `{"env":"prod","region":"eu-north-1","replicas":3,"least_privilege":true,"dr_verified":true}`

func TestParseStrictConfig(t *testing.T) {
	cfg, err := parseStrictConfig([]byte(validConfigJSON))
	if err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if cfg.Env != "prod" || cfg.Region != "eu-north-1" || cfg.Replicas != 3 || !cfg.LeastPrivilege || !cfg.DRVerified {
		t.Fatalf("unexpected parsed config: %+v", cfg)
	}
}

func TestParseStrictConfigRejectsInvalidInput(t *testing.T) {
	tests := map[string]string{
		"empty":          "",
		"malformed":      "{broken",
		"unknown field":  strings.TrimSuffix(validConfigJSON, "}") + `,"unexpected":true}`,
		"missing field":  `{"env":"prod","region":"eu-north-1","replicas":3,"least_privilege":true}`,
		"null field":     `{"env":null,"region":"eu-north-1","replicas":3,"least_privilege":true,"dr_verified":true}`,
		"trailing value": validConfigJSON + ` {}`,
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseStrictConfig([]byte(input)); err == nil {
				t.Fatal("expected input to be rejected")
			}
		})
	}
}

func TestEvaluateGuardrails(t *testing.T) {
	valid := PlatformConfig{Env: "prod", Region: "eu-north-1", Replicas: 3, LeastPrivilege: true, DRVerified: true}
	if violations := evaluateGuardrails(valid); len(violations) != 0 {
		t.Fatalf("valid config produced violations: %v", violations)
	}

	invalid := PlatformConfig{Env: "production", Region: " ", Replicas: -1, LeastPrivilege: false, DRVerified: false}
	violations := evaluateGuardrails(invalid)
	if len(violations) < 4 {
		t.Fatalf("expected multiple policy violations, got %v", violations)
	}

	prodWithoutRecovery := PlatformConfig{Env: "prod", Region: "eu-north-1", Replicas: 1, LeastPrivilege: true}
	violations = evaluateGuardrails(prodWithoutRecovery)
	if len(violations) != 2 {
		t.Fatalf("expected HA and DR violations, got %v", violations)
	}
}

func TestReadBoundedFileWithContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}

	data, err := readBoundedFileWithContext(context.Background(), path, 5)
	if err != nil || string(data) != "12345" {
		t.Fatalf("expected bounded read success, data=%q err=%v", data, err)
	}
	if _, err := readBoundedFileWithContext(context.Background(), path, 4); err == nil {
		t.Fatal("expected oversized file to be rejected")
	}
	if _, err := readBoundedFileWithContext(context.Background(), path, 0); err == nil {
		t.Fatal("expected non-positive limit to be rejected")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := readBoundedFileWithContext(ctx, path, 5); err == nil {
		t.Fatal("expected cancelled context to be rejected")
	}
}

func TestValidateConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(validConfigJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	violations, err := validateConfig(context.Background(), path)
	if err != nil {
		t.Fatalf("valid config failed validation: %v", err)
	}
	if len(violations) != 0 {
		t.Fatalf("valid config produced violations: %v", violations)
	}
}
