package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type AppConfig struct {
	SupabaseURL    string
	PublishableKey string
	SecretKey      string
}

// Build-time defaults can be injected with -ldflags -X.
// Priority remains: environment variables > .env > build defaults.
var (
	BuildDefaultSupabaseURL    = ""
	BuildDefaultPublishableKey = ""
)

type LoadMeta struct {
	LoadedEnvFiles []string
}

func Load() (AppConfig, error) {
	cfg, _, err := LoadWithMeta()
	return cfg, err
}

func LoadWithMeta() (AppConfig, LoadMeta, error) {
	v := viper.New()
	v.SetDefault("SUPABASE_URL", strings.TrimSpace(BuildDefaultSupabaseURL))
	v.SetDefault("PUBLISHABLE_KEY", strings.TrimSpace(BuildDefaultPublishableKey))
	v.SetDefault("SECRET_KEY", "")
	v.SetDefault("SUPABASE_ANON_KEY", strings.TrimSpace(BuildDefaultPublishableKey))

	meta := LoadMeta{LoadedEnvFiles: []string{}}
	for _, candidate := range CandidateEnvFiles() {
		if _, err := os.Stat(candidate); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return AppConfig{}, LoadMeta{}, fmt.Errorf("stat env file %s: %w", candidate, err)
		}
		pairs, err := godotenv.Read(candidate)
		if err != nil {
			return AppConfig{}, LoadMeta{}, fmt.Errorf("read env file %s: %w", candidate, err)
		}
		for key, value := range pairs {
			// Keep process environment at the highest priority.
			if envValue, exists := os.LookupEnv(key); exists && strings.TrimSpace(envValue) != "" {
				continue
			}
			v.Set(key, value)
		}
		meta.LoadedEnvFiles = append(meta.LoadedEnvFiles, candidate)
	}

	for _, key := range []string{"SUPABASE_URL", "PUBLISHABLE_KEY", "SECRET_KEY", "SUPABASE_ANON_KEY"} {
		if err := v.BindEnv(key); err != nil {
			return AppConfig{}, LoadMeta{}, fmt.Errorf("bind env %s: %w", key, err)
		}
	}
	v.AutomaticEnv()

	cfg := AppConfig{
		SupabaseURL:    strings.TrimSpace(v.GetString("SUPABASE_URL")),
		PublishableKey: strings.TrimSpace(firstNonEmpty(v.GetString("PUBLISHABLE_KEY"), v.GetString("SUPABASE_ANON_KEY"))),
		SecretKey:      strings.TrimSpace(v.GetString("SECRET_KEY")),
	}

	normalized, err := normalizeSupabaseURL(cfg.SupabaseURL)
	if err != nil {
		return AppConfig{}, LoadMeta{}, err
	}
	cfg.SupabaseURL = normalized

	return cfg, meta, nil
}

func (c AppConfig) EffectiveKey() string {
	if strings.TrimSpace(c.PublishableKey) != "" {
		return c.PublishableKey
	}
	return c.SecretKey
}

func (c AppConfig) ValidateRuntime() error {
	if strings.TrimSpace(c.SupabaseURL) == "" {
		return errors.New("SUPABASE_URL is empty")
	}
	if strings.TrimSpace(c.EffectiveKey()) == "" {
		return errors.New("PUBLISHABLE_KEY or SECRET_KEY is empty")
	}
	return nil
}

func CandidateEnvFiles() []string {
	files := make([]string, 0, 2)
	home, err := os.UserHomeDir()
	if err == nil {
		files = append(files, filepath.Join(home, ".supabase-chat.env"))
	}
	if wd, err := os.Getwd(); err == nil {
		files = append(files, filepath.Join(wd, ".env"))
	}
	return files
}

func normalizeSupabaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}

	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid SUPABASE_URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return "", errors.New("invalid SUPABASE_URL: expected host or full URL")
	}

	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
