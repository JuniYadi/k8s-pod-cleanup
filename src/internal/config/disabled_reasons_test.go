package config

import "testing"

func TestParseDisabledReasons(t *testing.T) {
	cfg, err := ParseFlagsWithArgs([]string{"--disabled-reasons=unready, pending_stalled,crashloop_or_image_error"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range []string{"unready", "pending_stalled", "crashloop_or_image_error"} {
		if !cfg.DisabledReasons[r] {
			t.Errorf("expected %q to be disabled, got %v", r, cfg.DisabledReasons)
		}
	}
	if len(cfg.DisabledReasons) != 3 {
		t.Errorf("expected 3 disabled reasons, got %v", cfg.DisabledReasons)
	}
}

func TestParseDisabledReasonsDefaultEmpty(t *testing.T) {
	cfg, err := ParseFlagsWithArgs(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.DisabledReasons) != 0 {
		t.Errorf("expected no disabled reasons by default, got %v", cfg.DisabledReasons)
	}
}

func TestParseDisabledReasonsEnv(t *testing.T) {
	t.Setenv("DISABLED_REASONS", "unready")
	cfg, err := ParseFlagsWithArgs(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.DisabledReasons["unready"] {
		t.Errorf("expected unready disabled from env, got %v", cfg.DisabledReasons)
	}
}

func TestParseDisabledReasonsRejectsUnknown(t *testing.T) {
	if _, err := ParseFlagsWithArgs([]string{"--disabled-reasons=unready,crashloop"}); err == nil {
		t.Fatal("expected an error for an unknown reason code")
	}
}
