package vanitygo

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewValidation(t *testing.T) {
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
			rd, err := New(tc.cfg)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("New() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("New() unexpected error: %v", err)
			}
			repos := rd.domains["example.com"]
			if len(repos) != 1 || repos[0].VCS != DefaultVCS || repos[0].Name != "pkg" {
				t.Errorf("unexpected normalized repo: %+v", repos)
			}
		})
	}
}

func TestRedirectorServeHTTP(t *testing.T) {
	dir := t.TempDir()
	defPath := filepath.Join(dir, "index.html")
	const defContent = "<html><body>default page</body></html>"
	if err := os.WriteFile(defPath, []byte(defContent), 0o600); err != nil {
		t.Fatalf("write default file: %v", err)
	}

	rd, err := New(&Config{
		DefaultFile: defPath,
		Domains: []Domain{
			{
				Name:      "kucharczyk.im",
				IsDefault: true,
				Repos: []Repo{
					{
						Name:         "vanitygo",
						RedirectURL:  "https://github.com/quhar/vanitygo",
						RedirectHTTP: "https://pkg.go.dev/kucharczyk.im/vanitygo",
						GoSource:     "_ https://github.com/quhar/vanitygo/tree/master{/dir} https://github.com/quhar/vanitygo/blob/master{/dir}/{file}#L{line}",
					},
					{
						Name:        "tools",
						VCS:         "hg",
						RedirectURL: "https://hg.example.com/tools",
					},
					{
						Name:        "tools/special",
						RedirectURL: "https://github.com/quhar/special-tool",
					},
				},
			},
			{
				Name: "alt.example.org",
				Repos: []Repo{
					{
						Name:        "app",
						RedirectURL: "https://gitlab.com/org/app",
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}

	t.Run("go-get root package", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/vanitygo?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("Content-Type = %q, want text/html", ct)
		}
		body := rec.Body.String()
		wantImport := `<meta name="go-import" content="kucharczyk.im/vanitygo git https://github.com/quhar/vanitygo">`
		if !strings.Contains(body, wantImport) {
			t.Errorf("body missing %q:\n%s", wantImport, body)
		}
		wantSource := `<meta name="go-source" content="kucharczyk.im/vanitygo _ https://github.com/quhar/vanitygo/tree/master{/dir} https://github.com/quhar/vanitygo/blob/master{/dir}/{file}#L{line}">`
		if !strings.Contains(body, wantSource) {
			t.Errorf("body missing %q:\n%s", wantSource, body)
		}
		wantRefresh := `<meta http-equiv="refresh" content="0; url=https://pkg.go.dev/kucharczyk.im/vanitygo">`
		if !strings.Contains(body, wantRefresh) {
			t.Errorf("body missing %q:\n%s", wantRefresh, body)
		}
	})

	t.Run("go-get subpackage uses repository root prefix", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/vanitygo/cmd/vanitygo?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		wantImport := `<meta name="go-import" content="kucharczyk.im/vanitygo git https://github.com/quhar/vanitygo">`
		if !strings.Contains(body, wantImport) {
			t.Errorf("subpackage body should use repo root import prefix %q:\n%s", wantImport, body)
		}
	})

	t.Run("longest repo prefix wins for nested repos", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/tools/special/sub?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		body := rec.Body.String()
		wantImport := `<meta name="go-import" content="kucharczyk.im/tools/special git https://github.com/quhar/special-tool">`
		if !strings.Contains(body, wantImport) {
			t.Errorf("body missing %q:\n%s", wantImport, body)
		}
	})

	t.Run("repo prefix requires path segment boundary", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/toolshed?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if rec.Body.String() != defContent {
			t.Errorf("expected default page for non-matching prefix, got: %s", rec.Body.String())
		}
	})

	t.Run("custom VCS preserved", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/tools?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		body := rec.Body.String()
		wantImport := `<meta name="go-import" content="kucharczyk.im/tools hg https://hg.example.com/tools">`
		if !strings.Contains(body, wantImport) {
			t.Errorf("body missing %q:\n%s", wantImport, body)
		}
		if strings.Contains(body, "go-source") {
			t.Errorf("did not expect go-source tag when empty:\n%s", body)
		}
		if strings.Contains(body, "http-equiv") {
			t.Errorf("did not expect refresh tag when RedirectHTTP is empty:\n%s", body)
		}
	})

	t.Run("host lookup strips port and ignores case", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://ALT.EXAMPLE.ORG:8090/app?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		body := rec.Body.String()
		wantImport := `<meta name="go-import" content="alt.example.org/app git https://gitlab.com/org/app">`
		if !strings.Contains(body, wantImport) {
			t.Errorf("body missing %q:\n%s", wantImport, body)
		}
	})

	t.Run("unknown host falls back to default domain", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://unknown.local:8090/vanitygo?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		body := rec.Body.String()
		wantImport := `<meta name="go-import" content="kucharczyk.im/vanitygo git https://github.com/quhar/vanitygo">`
		if !strings.Contains(body, wantImport) {
			t.Errorf("body missing %q:\n%s", wantImport, body)
		}
	})

	t.Run("browser request redirects when RedirectHTTP is set", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/vanitygo", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
		}
		if loc := rec.Header().Get("Location"); loc != "https://pkg.go.dev/kucharczyk.im/vanitygo" {
			t.Errorf("Location = %q, want %q", loc, "https://pkg.go.dev/kucharczyk.im/vanitygo")
		}
	})

	t.Run("browser request serves default page when RedirectHTTP is empty", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/tools", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if rec.Body.String() != defContent {
			t.Errorf("body = %q, want %q", rec.Body.String(), defContent)
		}
	})

	t.Run("HEAD request returns headers with empty body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodHead, "http://kucharczyk.im/vanitygo?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if rec.Body.Len() != 0 {
			t.Errorf("HEAD body length = %d, want 0", rec.Body.Len())
		}
	})

	t.Run("non-GET method returns 405 without default body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://kucharczyk.im/vanitygo?go-get=1", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("Allow = %q, want %q", allow, "GET, HEAD")
		}
		if strings.Contains(rec.Body.String(), defContent) {
			t.Errorf("405 response should not include default file body: %q", rec.Body.String())
		}
	})

	t.Run("invalid go-get query parameter falls back to browser handling", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://kucharczyk.im/tools?go-get=2", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if rec.Body.String() != defContent {
			t.Errorf("body = %q, want %q", rec.Body.String(), defContent)
		}
	})
}

func TestDefaultFileHandling(t *testing.T) {
	t.Run("empty default file returns 404", func(t *testing.T) {
		rd, err := New(&Config{
			Domains: []Domain{{
				Name:  "example.com",
				Repos: []Repo{{Name: "pkg", RedirectURL: "https://github.com/org/pkg"}},
			}},
		})
		if err != nil {
			t.Fatalf("New() unexpected error: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "http://example.com/unknown", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("missing default file returns 500", func(t *testing.T) {
		rd, err := New(&Config{
			DefaultFile: filepath.Join(t.TempDir(), "does-not-exist.html"),
		})
		if err != nil {
			t.Fatalf("New() unexpected error: %v", err)
		}

		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		rec := httptest.NewRecorder()
		rd.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}
