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

	t.Run("invalid config values rejected by LoadConfig", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "invalid.json")
		content := `{"domains":[{"name":"example.com","repos":[{"name":"pkg"}]}]}`
		if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
			t.Fatalf("write invalid config: %v", err)
		}
		if _, err := LoadConfig(cfgPath); err == nil {
			t.Fatal("LoadConfig(invalid config) expected validation error, got nil")
		}
	})
}

func TestConfigValidateAndNormalize(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name:    "nil config",
			cfg:     nil,
			wantErr: true,
		},
		{
			name: "empty domain name",
			cfg: &Config{
				Domains: []Domain{{Name: "  "}},
			},
			wantErr: true,
		},
		{
			name: "duplicate domain",
			cfg: &Config{
				Domains: []Domain{
					{Name: "example.com"},
					{Name: "EXAMPLE.COM"},
				},
			},
			wantErr: true,
		},
		{
			name: "multiple default domains",
			cfg: &Config{
				Domains: []Domain{
					{Name: "a.example.com", IsDefault: true},
					{Name: "b.example.com", IsDefault: true},
				},
			},
			wantErr: true,
		},
		{
			name: "empty repo name",
			cfg: &Config{
				Domains: []Domain{{
					Name:  "example.com",
					Repos: []Repo{{Name: "/", RedirectURL: "https://github.com/org/repo"}},
				}},
			},
			wantErr: true,
		},
		{
			name: "duplicate repo name",
			cfg: &Config{
				Domains: []Domain{{
					Name: "example.com",
					Repos: []Repo{
						{Name: "pkg", RedirectURL: "https://github.com/org/pkg"},
						{Name: "/pkg/", RedirectURL: "https://github.com/org/pkg2"},
					},
				}},
			},
			wantErr: true,
		},
		{
			name: "empty redirect url",
			cfg: &Config{
				Domains: []Domain{{
					Name:  "example.com",
					Repos: []Repo{{Name: "pkg"}},
				}},
			},
			wantErr: true,
		},
		{
			name: "valid config defaults VCS to git",
			cfg: &Config{
				Domains: []Domain{{
					Name:      "Example.COM/",
					IsDefault: true,
					Repos:     []Repo{{Name: "/pkg/", RedirectURL: "https://github.com/org/pkg"}},
				}},
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Validate() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate() unexpected error: %v", err)
			}
			norm, err := tc.cfg.normalize()
			if err != nil {
				t.Fatalf("normalize() unexpected error: %v", err)
			}
			if len(norm.Domains) != 1 || norm.Domains[0].Name != "example.com" {
				t.Fatalf("unexpected normalized domains: %+v", norm.Domains)
			}
			repos := norm.Domains[0].Repos
			if len(repos) != 1 || repos[0].VCS != defaultVCS || repos[0].Name != "pkg" || repos[0].domain != "example.com" {
				t.Errorf("unexpected normalized repo: %+v", repos)
			}
		})
	}
}
