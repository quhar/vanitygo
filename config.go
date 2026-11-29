package vanitygo

// File config.go contains code to handle configuration.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

// DefaultVCS is the default version control system used when a repo does not specify one.
const DefaultVCS = "git"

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

// LoadConfig loads configuration from the provided JSON file.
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
	return &config, nil
}
