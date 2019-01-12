package vanitygo

// File config.go contains code to handle configuration.

import (
	"encoding/json"
	"errors"
	"log"
	"os"
)

const DefaultVCS = "git"

// Config contains service configuration.
type Config struct {
	DefaultFile string   `json:"default_file"`
	Domains     []Domain `json:"domains"`
}

type Domain struct {
	Name      string `json:"name"`
	Repos     []Repo `json:"repos"`
	IsDefault bool   `json:"is_default"`
}

// Repo describes single repository.
type Repo struct {
	domain       string
	Name         string `json:"name"`
	VCS          string `json:"vcs"`
	RedirectURL  string `json:"redirect_url"`
	RedirectHTTP string `json:"redirect_http"`
}

// LoadConfig loads configuration from provided JSON file.
func LoadConfig(fName string) (*Config, error) {
	if fName == "" {
		return nil, errors.New("config file name cannot be empty")
	}
	f, err := os.Open(fName)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	config := &Config{}
	d := json.NewDecoder(f)
	err = d.Decode(config)
	if err != nil {
		log.Fatal(err)
	}
	return config, nil
}
