# Integration Tests for config-sidecar CLI

This folder contains integration tests for the config-sidecar CLI tool. All tests use a mock config API server and cover:

- CLI usage with config file (multi-template)
- CLI usage with positional template/output arguments
- Strict schema validation (valid/invalid configs)
- Environment variable injection
- Error handling (missing template, output dir, etc.)

## Running Tests

Run all tests from the project root:

```
cd test/integration
GO111MODULE=on go test -v ./...
```

## Test Files

- `mock_server.go`: Mock config API server
- `cli_config_test.go`: Config file/multi-template test
- `cli_positional_test.go`: Positional argument test
- `cli_validation_test.go`: Schema validation test
- `cli_env_test.go`: Environment variable injection test
- `cli_error_test.go`: Error handling tests
