// Package vanitygo redirects go get requests from vanity domains to VCS repositories.
package vanitygo

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"
)

const (
	goGetKey   = "go-get"
	goGetValue = "1"
)

// Redirector serves Go vanity import metadata and browser redirects.
type Redirector struct {
	domains      map[string][]Repo
	defaultRepos []Repo
	defFile      string
}

const respTmplTxt = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="go-import" content="{{.ImportPrefix}} {{.VCS}} {{.Redirect}}">
{{- if .GoSource}}
<meta name="go-source" content="{{.ImportPrefix}} {{.GoSource}}">
{{- end}}
{{- if .RedirectHTTP}}
<meta http-equiv="refresh" content="0; url={{.RedirectHTTP}}">
{{- end}}
</head>
<body>
{{- if .RedirectHTTP}}
Redirecting to <a href="{{.RedirectHTTP}}">{{.RedirectHTTP}}</a>...
{{- end}}
</body>
</html>
`

type templateData struct {
	ImportPrefix string
	VCS          string
	Redirect     string
	RedirectHTTP string
	GoSource     string
}

var respTmpl = template.Must(template.New("response").Parse(respTmplTxt))

// New creates a new Redirector from the provided configuration.
func New(cnf *Config) (*Redirector, error) {
	if cnf == nil {
		return nil, errors.New("config cannot be nil")
	}

	rd := &Redirector{
		domains: make(map[string][]Repo, len(cnf.Domains)),
		defFile: strings.TrimSpace(cnf.DefaultFile),
	}

	hasDefault := false
	for _, d := range cnf.Domains {
		domainName := strings.TrimRight(strings.ToLower(strings.TrimSpace(d.Name)), "/")
		if domainName == "" {
			return nil, errors.New("domain name cannot be empty")
		}
		if _, exists := rd.domains[domainName]; exists {
			return nil, fmt.Errorf("duplicate domain %q", domainName)
		}
		if d.IsDefault {
			if hasDefault {
				return nil, errors.New("multiple default domains configured")
			}
			hasDefault = true
		}

		seen := make(map[string]struct{}, len(d.Repos))
		repos := make([]Repo, 0, len(d.Repos))
		for _, r := range d.Repos {
			name := strings.Trim(strings.TrimSpace(r.Name), "/")
			if name == "" {
				return nil, fmt.Errorf("domain %q: repo name cannot be empty", domainName)
			}
			if _, exists := seen[name]; exists {
				return nil, fmt.Errorf("domain %q: duplicate repo %q", domainName, name)
			}
			seen[name] = struct{}{}

			redirectURL := strings.TrimSpace(r.RedirectURL)
			if redirectURL == "" {
				return nil, fmt.Errorf("domain %q repo %q: redirect_url cannot be empty", domainName, name)
			}

			vcs := strings.TrimSpace(r.VCS)
			if vcs == "" {
				vcs = DefaultVCS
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

		// Sort longest prefixes first so nested repo paths match before parent paths.
		slices.SortFunc(repos, func(a, b Repo) int {
			return cmp.Compare(len(b.Name), len(a.Name))
		})

		rd.domains[domainName] = repos
		if d.IsDefault {
			rd.defaultRepos = repos
		}
	}

	return rd, nil
}

// ServeHTTP handles incoming HTTP requests.
func (r *Redirector) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	repo, ok := r.matchRepo(req.Host, req.URL.Path)
	if !ok {
		r.handleDefault(w, req)
		return
	}

	if isGoGet(req) {
		r.serveGoImport(w, req, repo)
		return
	}

	if repo.RedirectHTTP != "" {
		http.Redirect(w, req, repo.RedirectHTTP, http.StatusFound)
		return
	}

	r.handleDefault(w, req)
}

// Handler is an alias for ServeHTTP kept for backwards compatibility.
func (r *Redirector) Handler(w http.ResponseWriter, req *http.Request) {
	r.ServeHTTP(w, req)
}

func (r *Redirector) lookupDomain(host string) []Repo {
	h := strings.ToLower(strings.TrimSpace(host))
	if repos, ok := r.domains[h]; ok {
		return repos
	}
	if hostname, _, err := net.SplitHostPort(h); err == nil {
		if repos, ok := r.domains[hostname]; ok {
			return repos
		}
	}
	return r.defaultRepos
}

func (r *Redirector) matchRepo(host, urlPath string) (Repo, bool) {
	repos := r.lookupDomain(host)
	if len(repos) == 0 {
		return Repo{}, false
	}

	cleaned := strings.Trim(path.Clean("/"+urlPath), "/")
	if cleaned == "" {
		return Repo{}, false
	}

	for _, repo := range repos {
		if cleaned == repo.Name || strings.HasPrefix(cleaned, repo.Name+"/") {
			return repo, true
		}
	}
	return Repo{}, false
}

func isGoGet(req *http.Request) bool {
	vals, ok := req.URL.Query()[goGetKey]
	if !ok {
		return false
	}
	if len(vals) != 1 || vals[0] != goGetValue {
		slog.Warn("unexpected go-get query parameter", "expected", goGetValue, "values", vals, "url", req.URL.String())
		return false
	}
	return true
}

func (r *Redirector) handleDefault(w http.ResponseWriter, req *http.Request) {
	if r.defFile == "" {
		http.NotFound(w, req)
		return
	}

	f, err := os.Open(r.defFile)
	if err != nil {
		slog.Error("failed to open default file", "file", r.defFile, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		slog.Error("failed to stat default file", "file", r.defFile, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	http.ServeContent(w, req, stat.Name(), stat.ModTime(), f)
}

func (r *Redirector) serveGoImport(w http.ResponseWriter, req *http.Request, repo Repo) {
	d := templateData{
		ImportPrefix: repo.domain + "/" + repo.Name,
		VCS:          repo.VCS,
		Redirect:     repo.RedirectURL,
		RedirectHTTP: repo.RedirectHTTP,
		GoSource:     repo.GoSource,
	}

	var buf bytes.Buffer
	if err := respTmpl.Execute(&buf, d); err != nil {
		slog.Error("failed to render go-import template", "import_prefix", d.ImportPrefix, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	slog.Info("serving go-import", "host", req.Host, "path", req.URL.Path, "import_prefix", d.ImportPrefix, "vcs", d.VCS, "repo", d.Redirect)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if req.Method == http.MethodHead {
		return
	}
	if _, err := buf.WriteTo(w); err != nil {
		slog.Error("failed to write response", "err", err)
	}
}
