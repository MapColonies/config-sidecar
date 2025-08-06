# config-sidecar

A Go-based CLI tool to fetch configuration from a central service, apply Go templating (with Sprig), and output config files for third-party services.

---

## Usage

```sh
config-sidecar template \
  --config <config-file> \
  --config-name <name> \
  --version <version> \
  --schema-id <schema-id> \
  --template <template-file> \
  --output <output-file> \
  [--api-url <url>] \
  [--log-format <pretty|json>] \
  [--log-level <debug|info|error|fatal>]
```

All flags are under the `template` subcommand:

- `--config` (optional): Path to config file (yaml/toml/json)
- `--config-name` (required): Name of the config to fetch
- `--version` (default: latest): Version of the config
- `--schema-id` (required for CLI flags): Schema ID for the config
- `--template` (required): Path to the Go template file
- `--output` (required): Path to output the rendered config file
- `--api-url` (default: http://localhost:8080/api): Config API base URL
- `--log-format` (default: pretty): Log format, either `pretty` (human-readable) or `json` (OpenTelemetry-compatible JSON)
- `--log-level` (default: info): Log level: debug, info, error, fatal

---

## Example

```sh
config-sidecar template \
  --config ./config.yaml \
  --config-name opa \
  --schema-id opa-v1 \
  --template ./opa.tmpl \
  --output /etc/opa/config.yaml \
  --api-url http://config-server/api \
  --log-format json
```

### Example Template (`opa.tmpl`)

```gotemplate
{{- /* Example OPA config template using Sprig functions */ -}}
services:
  example:
    url: {{ .service_url }}
    credentials:
      bearer:
        token: {{ .token | b64enc }}
labels:
  env: {{ .env | upper }}
```

### Example Result

```yaml
services:
  example:
    url: https://opa.example.com
    credentials:
      bearer:
        token: c2VjcmV0LXRva2Vu
labels:
  env: PROD
```

---

## Features

- Fetches config from REST API
- Applies Go templates with Sprig functions
- Outputs config file for third-party services
- Validates config against JSON schema before rendering
- Structured logging (pretty or JSON)
- Detailed error handling

---

## Logging & Error Handling

- Select log format with `--log-format pretty` (default) or `--log-format json` for OpenTelemetry-compatible logs.
- All errors, including API failures, are logged in the selected format.
- If the API returns an error (e.g., 400 Bad Request), the CLI displays detailed error information parsed from the response body.

### Example Error Output (Pretty)

```
2025/08/06 09:25:51 ERROR: HTTP request failed: Get "http://localhost:8080/api/config/invalid/latest?schemaId=invalid": dial tcp 127.0.0.1:8080: connect: connection refused
2025/08/06 09:25:51 ERROR: Failed to fetch config: Get "http://localhost:8080/api/config/invalid/latest?schemaId=invalid": dial tcp 127.0.0.1:8080: connect: connection refused
```

### Example Error Output (JSON)

```json
{"message":"HTTP request failed: Get \"http://localhost:8080/api/config/invalid/latest?schemaId=invalid\": dial tcp 127.0.0.1:8080: connect: connection refused","severity":"ERROR","timestamp":"2025-08-06T09:25:56.375562998+03:00"}
{"message":"Failed to fetch config: Get \"http://localhost:8080/api/config/invalid/latest?schemaId=invalid\": dial tcp 127.0.0.1:8080: connect: connection refused","severity":"ERROR","timestamp":"2025-08-06T09:25:56.375650533+03:00"}
```

---

## Configuration Validation

The CLI automatically validates your config file against `config.schema.json` before running the `template` subcommand. If your config is invalid, you will see detailed error messages and the CLI will exit.

Example error output:

```
FATAL: Config validation failed:
FATAL: config-name is required
FATAL: template is required
FATAL: output is required
```

---

## Project Structure

- `cmd/` - CLI entrypoint and commands
- `internal/api/` - HTTP client
- `internal/config/` - Config loader
- `internal/template/` - Template engine
- `internal/log/` - Logging

---

## Requirements

- Go 1.24+
- Cobra CLI
- Masterminds/sprig

---

## Generate the API client

```sh
go tool oapi-codegen -config oapi-codegen.yaml openapi3.yaml
```

---

## License

MIT

---

## Configuration Schema for VS Code

A JSON schema is provided for config validation and editor integration:

- **File:** `cmd/config-sidecar/config.schema.json`
- **Usage:**
  - VS Code will automatically detect the schema for `config.yaml`/`test.yaml` if you add this to your workspace settings:

```json
{
  "yaml.schemas": {
    "./cmd/config-sidecar/config.schema.json": ["config.yaml", "test.yaml"]
  }
}
```

- This enables autocompletion, validation, and documentation for all config options in your editor.

### Schema Options

| Option      | Type   | Required | Description                                              |
| ----------- | ------ | -------- | -------------------------------------------------------- |
| config      | string | No       | Path to config file (yaml/toml/json)                     |
| config-name | string | Yes      | Name of the config to fetch                              |
| version     | string | No       | Version of the config (default: latest)                  |
| schema-id   | string | Yes      | Schema ID for the config (required in config files and CLI flags) |
| template    | string | Yes      | Path to the Go template file                             |
| output      | string | Yes      | Path to output the rendered config file                  |
| api-url     | string | No       | Config API base URL (default: http://localhost:8080/api) |
| log-format  | string | No       | Log format: pretty or json (default: pretty)             |
| log-level   | string | No       | Log level: debug, info, error, fatal (default: info)     |

`schema-id` is required in both config files and CLI flags.

---

## Integration Testing

Integration tests are provided to ensure CLI correctness and reliability. Tests cover:

- Valid/invalid config file validation
- CLI flag combinations
- Template rendering
- Error handling (missing template, output directory, API failures)
- Environment variable injection

To run all tests:

```sh
go test ./test/integration -v
```

To run tests multiple times and in parallel (to check for race conditions):

```sh
go test ./test/integration -count=3 -parallel=4
```
