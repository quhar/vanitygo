package vanitygo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.json")
		content := `{
			"default_file": "/var/www/index.html",
			"domains": [
				{
					"name": "kucharczyk.im",
					"is_default": true,
					"repos": [
						{
							"name": "vanitygo",
							"vcs": "git",
							"redirect_url": "https://github.com/quhar/vanitygo",
							"redirect_http": "https://pkg.go.dev/kucharczyk.im/vanitygo",
							"go_source": "_ https://github.com/quhar/vanitygo/tree/master{/dir} https://github.com/quhar/vanitygo/blob/master{/dir}/{file}#L{line}"
						}
					]
				}
			]
		}`
		if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}

		cfg, err := LoadConfig(cfgPath)
		if err != nil {
			t.Fatalf("LoadConfig() unexpected error: %v", err)
		}
		if cfg.DefaultFile != "/var/www/index.html" {
			t.Errorf("DefaultFile = %q, want %q", cfg.DefaultFile, "/var/www/index.html")
		}
		if len(cfg.Domains) != 1 {
			t.Fatalf("len(Domains) = %d, want 1", len(cfg.Domains))
		}
		if len(cfg.Domains[0].Repos) != 1 {
			t.Fatalf("len(Repos) = %d, want 1", len(cfg.Domains[0].Repos))
		}
		repo := cfg.Domains[0].Repos[0]
		if repo.Name != "vanitygo" || repo.VCS != "git" || repo.RedirectURL != "https://github.com/quhar/vanitygo" {
			t.Errorf("unexpected repo: %+v", repo)
		}
		if repo.GoSource == "" {
			t.Errorf("expected GoSource to be populated")
		}
	})

	t.Run("empty filename", func(t *testing.T) {
		if _, err := LoadConfig(""); err == nil {
			t.Fatal("LoadConfig(\"\") expected error, got nil")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if _, err := LoadConfig(filepath.Join(t.TempDir(), "missing.json")); err == nil {
			t.Fatal("LoadConfig(missing) expected error, got nil")
		}
	})

	t.Run("invalid JSON returns error instead of exiting", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "bad.json")
		if err := os.WriteFile(cfgPath, []byte(`{not valid json`), 0o600); err != nil {
			t.Fatalf("write bad config: %v", err)
		}
		if _, err := LoadConfig(cfgPath); err == nil {
			t.Fatal("LoadConfig(invalid json) expected error, got nil")
		}
	})
}
