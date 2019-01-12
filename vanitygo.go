// Package vanitygo redirects go get from vanity domain to VCS.
package vanitygo

import (
	"errors"
	"html/template"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

const (
	goGetKey   = "go-get"
	goGetValue = "1"
)

// Redirector redirects.
type Redirector struct {
	repos   map[string]map[string]Repo
	defFile string
}

// TODO(quhar): Add go-source
// <meta name="go-source" content="gopkg.in/yaml.v2 _ https://github.com/go-yaml/yaml/tree/v2{/dir} https://github.com/go-yaml/yaml/blob/v2{/dir}/{file}#L{line}">

const respTmplTxt = `
<!DOCTYPE html><html>
    <head>
        <meta name="go-import" content="{{.Path}} {{.VCS}} {{.Redirect}}">
   		{{ if .RedirectHTTP}}
		<meta http-equiv="refresh" content="0; url={{ .RedirectHTTP }}" />
		{{end}}
    </head>
</html>
`

type data struct {
	Path         string
	Redirect     string
	RedirectHTTP string
	VCS          string
}

var respTmpl = template.Must(template.New("response").Parse(respTmplTxt))

// New returns new redirector.
func New(cnf *Config) (*Redirector, error) {
	if cnf == nil {
		return nil, errors.New("config cannot be empty")
	}
	rd := &Redirector{
		repos:   make(map[string]map[string]Repo),
		defFile: cnf.DefaultFile,
	}
	for _, d := range cnf.Domains {
		dm := make(map[string]Repo)
		for _, r := range d.Repos {
			r.domain = d.Name
			dm[r.Name] = r
		}
		rd.repos[d.Name] = dm
		if d.IsDefault {
			rd.repos[""] = dm
		}
	}
	return rd, nil
}

// Handler handles incomming requests.
func (r *Redirector) Handler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		status := http.StatusMethodNotAllowed
		http.Error(w, http.StatusText(status), status)
	}
	if !goGet(req) {
		r.handleDefault(w, req)
		return
	}
	path := req.URL.Path
	if strings.HasPrefix(path, "/") {
		path = path[1:]
	}
	elems := strings.SplitN(path, "/", 2)
	repos, ok := r.repos[req.Host]
	if !ok {
		repos = r.repos[""]
	}
	repo, ok := repos[elems[0]]
	if !ok {
		r.handleDefault(w, req)
		return
	}
	redirect(w, req, repo)
}

func goGet(req *http.Request) bool {
	gGet, ok := req.URL.Query()[goGetKey]
	if !ok {
		return false
	}
	if len(gGet) != 1 || gGet[0] != goGetValue {
		log.Printf("Got request with get-go but not %q: %v", goGetValue, req.URL)
		return false
	}
	return true
}

func (r *Redirector) handleDefault(w http.ResponseWriter, req *http.Request) {
	d, err := ioutil.ReadFile(r.defFile)
	if err != nil {
		http.Error(w, "something went wrong", http.StatusInternalServerError)
	}
	if _, err := w.Write(d); err != nil {
		log.Printf("failed to send default page")
	}
}

func redirect(w http.ResponseWriter, req *http.Request, repo Repo) {
	d := &data{
		Path:         repo.domain + req.URL.Path,
		Redirect:     repo.RedirectURL,
		RedirectHTTP: repo.RedirectHTTP,
		VCS:          repo.VCS,
	}
	log.Printf("Redirecting %q to %+v", req.URL, d)
	if err := respTmpl.Execute(w, d); err != nil {
		http.Error(w, "something went wrong", http.StatusInternalServerError)
	}
}
