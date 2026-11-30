# docker-vals

A Docker Compose [provider service](https://docs.docker.com/compose/how-tos/use-providers/) plugin that resolves `ref+<backend>://` URIs via [helmfile/vals](https://github.com/helmfile/vals) and injects them as environment variables into dependent containers.

Works with every backend vals supports, including AWS SSM, AWS Secrets Manager, HashiCorp Vault, 1Password, GCP Secret Manager, Azure Key Vault, Kubernetes, SOPS and more.

## Requirements

- **Docker Compose v5.2.0+** (required for `rawsetenv` protocol support; older versions will not work)
- Credentials for each backend you reference, available on the host where `docker compose` runs (see the [vals README](https://github.com/helmfile/vals#supported-backends))

## Install

docker-vals is a single binary that Docker runs as a CLI plugin. Docker looks for it at `~/.docker/cli-plugins/docker-vals` (`%USERPROFILE%\.docker\cli-plugins\docker-vals.exe` on Windows).

### Install script

```bash
curl -fsSL https://raw.githubusercontent.com/estie-inc/docker-vals/main/install.sh | sh
```

The script downloads the binary for your platform from the latest release and places it at `~/.docker/cli-plugins/docker-vals`. To install a specific release, pass its tag:

```bash
curl -fsSL https://raw.githubusercontent.com/estie-inc/docker-vals/main/install.sh | sh -s v0.3.0
```

### Manual install

Download the binary for your platform and `SHA256SUMS` from the latest release (v0.3.1 or later). Use `curl` rather than a browser: on macOS, Gatekeeper blocks binaries that are not notarized once a browser marks them as downloaded.

```bash
curl -fsSLO https://github.com/estie-inc/docker-vals/releases/latest/download/docker-vals-darwin-arm64 # docker-vals-<os>-<arch>
curl -fsSLO https://github.com/estie-inc/docker-vals/releases/latest/download/SHA256SUMS
grep docker-vals-darwin-arm64 SHA256SUMS | shasum -a 256 -c   # Linux: sha256sum -c
```

To also confirm that the binary was built by this repository's release workflow, check its [build provenance attestation](https://docs.github.com/en/actions/security-guides/using-artifact-attestations-to-establish-provenance-for-builds) with the GitHub CLI:

```bash
gh attestation verify docker-vals-darwin-arm64 --repo estie-inc/docker-vals
```

Then install it as a plugin:

```bash
mkdir -p ~/.docker/cli-plugins
mv docker-vals-darwin-arm64 ~/.docker/cli-plugins/docker-vals
chmod +x ~/.docker/cli-plugins/docker-vals
docker vals docker-cli-plugin-metadata
```

On Windows, place `docker-vals-windows-amd64.exe` at `%USERPROFILE%\.docker\cli-plugins\docker-vals.exe`.

### From source

With Go 1.27 or later:

```bash
make install
```

## Usage

Add a provider service to your compose.yaml:

```yaml
services:
  secrets:
    provider:
      type: vals
      options:
        env:
          - "DB_PASSWORD=ref+awsssm:///app-dev/db_password"
          - "API_KEY=ref+vault://secret/data/app#/api_key"
          - "GCP_CREDENTIALS=ref+gcpsecrets://my-project/gcp-creds"

  app:
    image: myapp
    depends_on:
      - secrets
    command: npm start
```

```bash
docker compose up
```

The plugin uses the `rawsetenv` protocol, so resolved values are injected into dependent services with their exact variable names. In the example above, `app` receives `DB_PASSWORD`, `API_KEY`, and `GCP_CREDENTIALS` as environment variables.

Values without the `ref+` prefix are passed through as-is.

## Backends

| Backend | URI |
|---------|-----|
| AWS SSM Parameter Store | `ref+awsssm:///path` |
| AWS Secrets Manager | `ref+awssecrets://name#/key` |
| HashiCorp Vault | `ref+vault://path#/key` |
| 1Password | `ref+op://vault/item/field` |
| GCP Secret Manager | `ref+gcpsecrets://project/secret` |
| Azure Key Vault | `ref+azurekeyvault://vault/secret` |
| Kubernetes | `ref+k8s://v1/Secret/namespace/name/key` |
| SOPS | `ref+sops://file#/key` |

See the [vals README](https://github.com/helmfile/vals#supported-backends) for the full list and each backend's credentials and options.

If 1Password is your only secret store, Docker's [Secrets Engine](https://docs.docker.com/reference/cli/docker/pass/#1password-configurable) can resolve `se://` references in `environment:` without docker-vals (its `docker pass plugins` commands are marked experimental).

## Tips

### Environment switching

Docker Compose expands `${VAR:-default}` inside provider options before docker-vals sees them, so standard variable substitution works inside `ref+` URIs:

```yaml
services:
  secrets:
    provider:
      type: vals
      options:
        env:
          - "DB_PASSWORD=ref+awsssm:///app-${VALS_ENV:-dev}/db_password"
          - "API_KEY=ref+awsssm:///app-${VALS_ENV:-dev}/api_key"

  app:
    image: myapp
    depends_on:
      - secrets
```

```bash
docker compose up                    # uses dev (default)
VALS_ENV=staging docker compose up   # uses staging
```

### Local override

Wrap a `ref+` URI in `${VAR:-...}` so a local env var can skip the secret backend entirely. When the env var is set, the value has no `ref+` prefix and is passed through without any backend lookup.

```yaml
services:
  secrets:
    provider:
      type: vals
      options:
        env:
          - "DB_PASSWORD=${DB_PASSWORD:-ref+awsssm:///app-dev/db_password}"
```

```bash
docker compose up                       # resolves via ref+ URI
DB_PASSWORD=localpass docker compose up  # uses local value, skips resolution
```

## Build

```bash
make build    # Build the binary for this machine
make test     # Run unit tests
make e2e      # Run E2E tests (requires Docker Compose v5.2.0+)
make install  # Build and install to ~/.docker/cli-plugins/
```

## License

MIT
