# docker-vals

A Docker Compose [provider service](https://docs.docker.com/compose/how-tos/use-providers/) plugin that resolves `ref+<backend>://` URIs via [helmfile/vals](https://github.com/helmfile/vals) and injects them as environment variables into dependent containers.

Run `docker compose up` and secrets from AWS SSM, Vault, 1Password, GCP Secret Manager, and more are automatically injected.

## Requirements

- **Docker Compose v5.2.0+** (required for `rawsetenv` protocol support; older versions will not work)
- Backend-specific tools and credentials must be configured on the host where `docker compose` runs. For example:
  - AWS SSM / Secrets Manager: AWS CLI with a valid SSO session or credentials
  - HashiCorp Vault: `VAULT_ADDR` and `VAULT_TOKEN` (or other auth)
  - GCP Secret Manager: `gcloud` CLI authenticated
  - 1Password: `op` CLI signed in
  - See the [vals README](https://github.com/helmfile/vals#supported-backends) for each backend's prerequisites

vals is embedded as a Go library. No separate installation required.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/estie-inc/docker-vals/main/install.sh | sh
```

Or specify a version:

```bash
curl -fsSL https://raw.githubusercontent.com/estie-inc/docker-vals/main/install.sh | sh -s v0.1.0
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
          - "AUTH0_CLIENT_SECRET=ref+awsssm:///app-stg/auth0_client_secret"
          - "DB_PASSWORD=ref+awsssm:///app-stg/db_password"
          - "API_KEY=ref+awssecrets://prod/api-keys#/stripe"

  app:
    image: myapp
    depends_on:
      - secrets
    command: npm start
```

```bash
docker compose up
```

The plugin uses the `rawsetenv` protocol, so resolved values are injected into dependent services with their exact variable names. In the example above, `app` receives `AUTH0_CLIENT_SECRET`, `DB_PASSWORD`, and `API_KEY` as environment variables.

Values without the `ref+` prefix are passed through as-is.

## Tips

### Environment switching

Docker Compose expands `${VAR:-default}` inside provider options before docker-vals sees them, so standard variable substitution works inside `ref+` URIs. Use it to switch between environments such as dev and stg from a single compose.yaml:

```yaml
services:
  secrets:
    provider:
      type: vals
      options:
        env:
          - "DB_PASSWORD=ref+awsssm:///app-${VALS_ENV:-stg}/db_password"
          - "API_KEY=ref+awsssm:///app-${VALS_ENV:-stg}/api_key"

  app:
    image: myapp
    depends_on:
      - secrets
```

```bash
docker compose up                  # uses stg (default)
VALS_ENV=dev docker compose up     # uses dev
```

### Local override

Wrap a `ref+` URI in `${VAR:-...}` so a local env var can skip the secret backend entirely. Values without the `ref+` prefix are passed through as-is, so when the env var is set, vals forwards it without any backend lookup. This is useful for local development against a local database.

```yaml
services:
  secrets:
    provider:
      type: vals
      options:
        env:
          - "DB_PASSWORD=${DB_PASSWORD:-ref+awsssm:///app-stg/db_password}"
```

```bash
docker compose up                       # resolves from SSM
DB_PASSWORD=localpass docker compose up  # uses local value, no SSM call
```

## Supported Backends

All backends supported by vals are available:

| Backend | URI |
|---------|-----|
| AWS SSM Parameter Store | `ref+awsssm:///path` |
| AWS Secrets Manager | `ref+awssecrets://name#/key` |
| HashiCorp Vault | `ref+vault://path#/key` |
| 1Password | `ref+op://vault/item/field` |
| GCP Secret Manager | `ref+gcpsecrets://project/secret` |
| Azure Key Vault | `ref+azurekeyvault://vault/secret` |
| SOPS | `ref+sops://file#/key` |

See the [vals README](https://github.com/helmfile/vals#supported-backends) for the full list.

## Build

```bash
make build    # Cross-compile binary via Docker
make test     # Run unit tests in Docker
make e2e      # Run E2E tests (requires Docker Compose v5.2.0+)
make install  # Build and install to ~/.docker/cli-plugins/
```

## License

MIT
