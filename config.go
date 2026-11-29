package vanitygo

// File config.go contains code to handle configuration.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

const defaultVCS = "git"

// Config contains service configuration.
type Config struct {
	DefaultFile string   `json:"default_file,omitempty"`
	Domains     []Domain `json:"domains"`
}

// Domain describes vanity import mappings for a single host.
type Domain struct {
	Name      string `json:"name"`
	Repos     []Repo `json:"repos"`
	IsDefault bool   `json:"is_default,omitempty"`
}

// Repo describes a single repository mapping.
type Repo struct {
	domain       string
	Name         string `json:"name"`
	VCS          string `json:"vcs,omitempty"`
	RedirectURL  string `json:"redirect_url"`
	RedirectHTTP string `json:"redirect_http,omitempty"`
	GoSource     string `json:"go_source,omitempty"`
}

// Validate checks that the configuration is valid.
func (c *Config) Validate() error {
	_, err := c.normalize()
	return err
}

func (c *Config) normalize() (*Config, error) {
	if c == nil {
		return nil, errors.New("config cannot be nil")
	}

	out := &Config{
		DefaultFile: strings.TrimSpace(c.DefaultFile),
		Domains:     make([]Domain, 0, len(c.Domains)),
	}

	seenDomains := make(map[string]struct{}, len(c.Domains))
	hasDefault := false
	for _, d := range c.Domains {
		domainName := strings.TrimRight(strings.ToLower(strings.TrimSpace(d.Name)), "/")
		if domainName == "" {
			return nil, errors.New("domain name cannot be empty")
		}
		if _, exists := seenDomains[domainName]; exists {
			return nil, fmt.Errorf("duplicate domain %q", domainName)
		}
		seenDomains[domainName] = struct{}{}

		if d.IsDefault {
			if hasDefault {
				return nil, errors.New("multiple default domains configured")
			}
			hasDefault = true
		}

		seenRepos := make(map[string]struct{}, len(d.Repos))
		repos := make([]Repo, 0, len(d.Repos))
		for _, r := range d.Repos {
			name := strings.Trim(strings.TrimSpace(r.Name), "/")
			if name == "" {
				return nil, fmt.Errorf("domain %q: repo name cannot be empty", domainName)
			}
			if _, exists := seenRepos[name]; exists {
				return nil, fmt.Errorf("domain %q: duplicate repo %q", domainName, name)
			}
			seenRepos[name] = struct{}{}

			redirectURL := strings.TrimSpace(r.RedirectURL)
			if redirectURL == "" {
				return nil, fmt.Errorf("domain %q repo %q: redirect_url cannot be empty", domainName, name)
			}

			vcs := strings.TrimSpace(r.VCS)
			if vcs == "" {
				vcs = defaultVCS
			}

			repos = append(repos, Repo{
				domain:       domainName,
				Name:         name,
				VCS:          vcs,
				RedirectURL:  redirectURL,
				RedirectHTTP: strings.TrimSpace(r.RedirectHTTP),
				GoSource:     strings.TrimSpace(r.GoSource),
			})
		}

		out.Domains = append(out.Domains, Domain{
			Name:      domainName,
			Repos:     repos,
			IsDefault: d.IsDefault,
		})
	}

	return out, nil
}

// LoadConfig loads and validates configuration from the provided JSON file.
func LoadConfig(fName string) (*Config, error) {
	if fName == "" {
		return nil, errors.New("config file name cannot be empty")
	}
	f, err := os.Open(fName)
	if err != nil {
		return nil, fmt.Errorf("open config %q: %w", fName, err)
	}
	defer f.Close()

	var config Config
	if err := json.NewDecoder(f).Decode(&config); err != nil {
		return nil, fmt.Errorf("decode config %q: %w", fName, err)
	}
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("validate config %q: %w", fName, err)
	}
	return &config, nil
}
