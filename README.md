# docker-vals

A Docker Compose [provider service](https://docs.docker.com/compose/how-tos/use-providers/) plugin that resolves `ref+<backend>://` URIs via [helmfile/vals](https://github.com/helmfile/vals) and injects them as environment variables into dependent containers.

Every backend vals supports works: AWS SSM, AWS Secrets Manager, HashiCorp Vault, 1Password, GCP Secret Manager, Azure Key Vault, Kubernetes, SOPS and more.

## Requirements

- **Docker Compose v5.2.0+** (required for `rawsetenv` protocol support; older versions will not work)
- Credentials for each backend you reference, available on the host where `docker compose` runs (see [Backends](#backends))

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/estie-inc/docker-vals/main/install.sh | sh
```

Or specify a version:

```bash
curl -fsSL https://raw.githubusercontent.com/estie-inc/docker-vals/main/install.sh | sh -s v0.3.0
```

Installs the plugin to `~/.docker/cli-plugins/docker-vals` (macOS / Linux).

On Windows, download `docker-vals-windows-amd64.exe` from the [Releases](https://github.com/estie-inc/docker-vals/releases/latest) page and place it at `%USERPROFILE%\.docker\cli-plugins\docker-vals.exe`.

To build from source instead:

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

Any `ref+` URI that vals understands can be used. Common backends and the credentials they read on the host:

| Backend | URI | Credentials |
|---------|-----|-------------|
| AWS SSM Parameter Store | `ref+awsssm:///path` | SSO session or credentials in `~/.aws/` |
| AWS Secrets Manager | `ref+awssecrets://name#/key` | SSO session or credentials in `~/.aws/` |
| HashiCorp Vault | `ref+vault://path#/key` | `VAULT_ADDR` and `VAULT_TOKEN` |
| 1Password | `ref+op://vault/item/field` | `OP_SERVICE_ACCOUNT_TOKEN`, or a signed-in `op` CLI when the token is unset or empty |
| GCP Secret Manager | `ref+gcpsecrets://project/secret` | Application Default Credentials |
| Azure Key Vault | `ref+azurekeyvault://vault/secret` | `az login`, or the `AZURE_*` environment variables |
| Kubernetes | `ref+k8s://v1/Secret/namespace/name/key` | A kubeconfig (`KUBECONFIG` or `~/.kube/config`) whose current context can read the Secret or ConfigMap |
| SOPS | `ref+sops://file#/key` | Keys that sops can decrypt the file with (age, PGP or a cloud KMS) |

See the [vals README](https://github.com/helmfile/vals#supported-backends) for the full list and each backend's options.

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
make build    # Cross-compile binary via Docker
make test     # Run unit tests in Docker
make e2e      # Run E2E tests (requires Docker Compose v5.2.0+)
make install  # Build and install to ~/.docker/cli-plugins/
```

## License

MIT
