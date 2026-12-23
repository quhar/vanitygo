# vanitygo

A minimal, zero-dependency Go vanity import redirector supporting custom domains backed by Git (or other VCS) repositories.

## How It Works

Go supports custom ("vanity") module and package import paths via the [Remote Import Paths](https://pkg.go.dev/cmd/go#hdr-Remote_import_paths) protocol:

1. When you run `go get kucharczyk.im/vanitygo` (or a subpackage such as `kucharczyk.im/vanitygo/cmd/vanitygo`), the `go` tool sends an HTTP(S) `GET` request to that URL with the `?go-get=1` query parameter.
2. `vanitygo` matches the request's `Host` header (case-insensitively, ignoring port, falling back to the `is_default` domain) and the longest configured repository prefix.
3. For `?go-get=1` requests, `vanitygo` returns an HTML document containing a `go-import` meta tag pointing to the repository root:

   ```html
   <meta name="go-import" content="kucharczyk.im/vanitygo git https://github.com/quhar/vanitygo">
   ```

   If `go_source` is configured, it also emits a [`go-source`](https://github.com/golang/gddo/wiki/Source-Code-Links) meta tag so documentation tools can link directly to directories and source lines. The `go` tool reads `go-import` and fetches the package from the backing VCS repository.
4. For regular browser visits (without `?go-get=1`):
   - If the matched repo defines `redirect_http`, `vanitygo` responds with an HTTP `302 Found` redirect (for example, to `pkg.go.dev` or GitHub).
   - Otherwise (or for unmatched paths), it serves `default_file`, or returns `404 Not Found` if `default_file` is empty.

## Configuration

See [config.example.json](config.example.json):

```json
{
  "default_file": "",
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
}
```

- `default_file` (optional): Path to a file served for unmatched requests or browser visits without `redirect_http`. Returns `404` when omitted.
- `vcs` (optional): Defaults to `"git"`.
- `redirect_http` (optional): Target URL for browser redirects (and `<meta http-equiv="refresh">`).
- `go_source` (optional): Value appended after the import prefix in `<meta name="go-source">`.

## Run Locally

```bash
go run ./cmd/vanitygo -config ./config.example.json -listen :8090
```

## Docker

The included [Dockerfile](Dockerfile) builds a static binary into a `FROM scratch` image with zero runtime dependencies and declares `/etc/vanitygo` as a `VOLUME` for external configuration.

Build the image:

```bash
docker build -t vanitygo .
```

Mount a host directory containing `config.json` (and optionally a `default_file` such as `index.html`) to `/etc/vanitygo`:

```bash
docker run --rm -p 8090:8090 \
  -v /path/to/your/config-dir:/etc/vanitygo:ro \
  vanitygo
```

Or specify a custom path inside any mounted directory using `-config`:

```bash
docker run --rm -p 8090:8090 \
  -v /path/to/your/config-dir:/config:ro \
  vanitygo -config /config/my-config.json
```

Test it:

```bash
curl -s "http://localhost:8090/vanitygo?go-get=1"
curl -i "http://localhost:8090/vanitygo"
```

Prebuilt images are published to GitHub Container Registry at `ghcr.io/quhar/vanitygo:latest`:

```bash
docker run --rm -p 8090:8090 --read-only \
  -v /path/to/your/config-dir:/etc/vanitygo:ro \
  ghcr.io/quhar/vanitygo:latest
```

## Development, CI/CD & Updates

```bash
go vet ./...
go test -race -v ./...
```

- **`.github/workflows/ci.yml`**: Builds the `FROM scratch` container image (running `go vet` and `go test -race ./...`), executes a container smoke test, and pushes `ghcr.io/quhar/vanitygo:latest` using the built-in `GITHUB_TOKEN` on pushes to `master`/`main`, tags (`v*`), and weekly on Mondays at 03:00 UTC.
- **`.github/dependabot.yml` / `renovate.json`**: Tracks weekly Go module, Docker base image, and GitHub Actions updates.
