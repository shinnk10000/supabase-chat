package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadWithMetaDefaultPriority(t *testing.T) {
	originalURL := BuildDefaultSupabaseURL
	originalKey := BuildDefaultPublishableKey
	defer func() {
		BuildDefaultSupabaseURL = originalURL
		BuildDefaultPublishableKey = originalKey
	}()

	tmpDir := t.TempDir()
	homeDir := filepath.Join(tmpDir, "home")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		t.Fatalf("create home dir: %v", err)
	}
	cwd := filepath.Join(tmpDir, "wd")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Fatalf("create cwd: %v", err)
	}

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	defer func() {
		_ = os.Chdir(oldWD)
	}()
	if err := os.Chdir(cwd); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	t.Setenv("HOME", homeDir)
	t.Setenv("SUPABASE_URL", "")
	t.Setenv("PUBLISHABLE_KEY", "")
	t.Setenv("SUPABASE_ANON_KEY", "")
	t.Setenv("SECRET_KEY", "")

	BuildDefaultSupabaseURL = "https://build-default.supabase.co"
	BuildDefaultPublishableKey = "build-publishable-key"

	t.Run("use build defaults when no env file", func(t *testing.T) {
		cfg, meta, err := LoadWithMeta()
		if err != nil {
			t.Fatalf("LoadWithMeta failed: %v", err)
		}
		if len(meta.LoadedEnvFiles) != 0 {
			t.Fatalf("expected no env files loaded, got %v", meta.LoadedEnvFiles)
		}
		if cfg.SupabaseURL != "https://build-default.supabase.co" {
			t.Fatalf("expected build default URL, got %q", cfg.SupabaseURL)
		}
		if cfg.PublishableKey != "build-publishable-key" {
			t.Fatalf("expected build default publishable key, got %q", cfg.PublishableKey)
		}
	})

	t.Run("env file overrides build defaults", func(t *testing.T) {
		envContent := "SUPABASE_URL=https://env-file.supabase.co\nPUBLISHABLE_KEY=env-file-key\n"
		if err := os.WriteFile(filepath.Join(cwd, ".env"), []byte(envContent), 0o644); err != nil {
			t.Fatalf("write .env: %v", err)
		}
		defer func() {
			_ = os.Remove(filepath.Join(cwd, ".env"))
		}()

		cfg, _, err := LoadWithMeta()
		if err != nil {
			t.Fatalf("LoadWithMeta failed: %v", err)
		}
		if cfg.SupabaseURL != "https://env-file.supabase.co" {
			t.Fatalf("expected .env URL, got %q", cfg.SupabaseURL)
		}
		if cfg.PublishableKey != "env-file-key" {
			t.Fatalf("expected .env publishable key, got %q", cfg.PublishableKey)
		}
	})

	t.Run("environment overrides env file", func(t *testing.T) {
		envContent := "SUPABASE_URL=https://env-file.supabase.co\nPUBLISHABLE_KEY=env-file-key\n"
		if err := os.WriteFile(filepath.Join(cwd, ".env"), []byte(envContent), 0o644); err != nil {
			t.Fatalf("write .env: %v", err)
		}
		defer func() {
			_ = os.Remove(filepath.Join(cwd, ".env"))
		}()

		t.Setenv("SUPABASE_URL", "https://process-env.supabase.co")
		t.Setenv("PUBLISHABLE_KEY", "process-env-key")

		cfg, _, err := LoadWithMeta()
		if err != nil {
			t.Fatalf("LoadWithMeta failed: %v", err)
		}
		if cfg.SupabaseURL != "https://process-env.supabase.co" {
			t.Fatalf("expected process env URL, got %q", cfg.SupabaseURL)
		}
		if cfg.PublishableKey != "process-env-key" {
			t.Fatalf("expected process env publishable key, got %q", cfg.PublishableKey)
		}
	})
}
