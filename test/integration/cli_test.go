package integration

import (
 "fmt"
	"testing"
)

func TestCLI_ConfigFile_MultiTemplate(t *testing.T) {
	suite := NewTestSuite(t)

	// Create template file
	suite.WriteFile("test.go.tpl", DefaultTemplate)

	// Create config file
	configContent := fmt.Sprintf(ValidConfigTemplate, suite.APIUrl())
	configPath := suite.WriteFile("config.yaml", []byte(configContent))

	// Set environment variable
	suite.SetEnv("CS_KEY", "value")

	// Execute command
	err := suite.ExecuteCommand("template", "--config", configPath)
	if err != nil {
		t.Fatalf("CLI failed: %v", err)
	}

	// Verify output files
	expectedContent := "key: value"
	suite.AssertFileExists("test1.out")
	suite.AssertFileExists("test2.out")
	suite.AssertFileContent("test1.out", expectedContent)
	suite.AssertFileContent("test2.out", expectedContent)
}

func TestCLI_PositionalArgs_MultipleTemplates(t *testing.T) {
	suite := NewTestSuite(t)

	// Create template file
	suite.WriteFile("test.go.tpl", DefaultTemplate)

	// Set environment variable
	suite.SetEnv("CS_KEY", "value")

	// Execute command with positional arguments
	err := suite.ExecuteCommand(
		"template",
		"--api-url", suite.APIUrl(),
		"--config-name", "test",
		"--schema-id", "test",
		"test.go.tpl:test1.out",
		"test.go.tpl:test2.out",
	)
	if err != nil {
		t.Fatalf("CLI failed: %v", err)
	}

	// Verify output files
	expectedContent := "key: value"
	suite.AssertFileExists("test1.out")
	suite.AssertFileExists("test2.out")
	suite.AssertFileContent("test1.out", expectedContent)
	suite.AssertFileContent("test2.out", expectedContent)
}

func TestCLI_EnvironmentVariable_Injection(t *testing.T) {
	suite := NewTestSuite(t)

	// Create environment template
	suite.WriteFile("test.go.tpl", DefaultEnvTemplate)

	// Set environment variable
	suite.SetEnv("CS_KEY", "envvalue")

	// Execute command
	err := suite.ExecuteCommand(
		"template",
		"--api-url", suite.APIUrl(),
		"--config-name", "test",
		"--schema-id", "test",
		"test.go.tpl:test1.out",
	)
	if err != nil {
		t.Fatalf("CLI failed: %v", err)
	}

	// Verify environment variable injection
	expectedContent := "env: envvalue"
	suite.AssertFileExists("test1.out")
	suite.AssertFileContent("test1.out", expectedContent)
}

func TestCLI_SchemaValidation_ValidConfig(t *testing.T) {
	suite := NewTestSuite(t)

	// Create template file
	suite.WriteFile("test.go.tpl", DefaultTemplate)

	// Create valid config file
	configContent := fmt.Sprintf(ValidConfigTemplate, suite.APIUrl())
	configPath := suite.WriteFile("valid.yaml", []byte(configContent))

	// Set environment variable
	suite.SetEnv("CS_KEY", "value")

	// Execute command - should succeed
	err := suite.ExecuteCommand("template", "--config", configPath)
	if err != nil {
		t.Fatalf("Valid config should succeed, but failed: %v", err)
	}

	// Verify files were created
	suite.AssertFileExists("test1.out")
	suite.AssertFileExists("test2.out")
}

func TestCLI_SchemaValidation_InvalidConfig(t *testing.T) {
	suite := NewTestSuite(t)

	// Create template file
	suite.WriteFile("test.go.tpl", DefaultTemplate)

	// Create invalid config file (missing templates array structure)
	configContent := fmt.Sprintf(InvalidConfigTemplate, suite.APIUrl())
	configPath := suite.WriteFile("invalid.yaml", []byte(configContent))

	// Set environment variable
	suite.SetEnv("CS_KEY", "value")

	// Execute command - should fail
	err := suite.ExecuteCommand("template", "--config", configPath)
	if err == nil {
		t.Fatal("Invalid config should fail, but succeeded")
	}

	// Verify error message contains validation info
	if err.Error() == "" {
		t.Error("Error message should not be empty")
	}

}

func TestCLI_Error_MissingTemplate(t *testing.T) {
	suite := NewTestSuite(t)

	// Don't create the template file - it should be missing
	suite.SetEnv("CS_KEY", "value")

	// Execute command with missing template
	err := suite.ExecuteCommand(
		"template",
		"--api-url", suite.APIUrl(),
		"--config-name", "test",
		"--schema-id", "test",
		"missing.tpl:test1.out",
	)

	// Should fail due to missing template
	if err == nil {
		t.Fatal("Expected error for missing template, but command succeeded")
	}

	// Verify meaningful error message
	if err.Error() == "" {
		t.Error("Error message should not be empty")
	}
}

func TestCLI_Error_MissingOutputDirectory(t *testing.T) {
	suite := NewTestSuite(t)

	// Create template file
	suite.WriteFile("test.go.tpl", DefaultTemplate)

	// Set environment variable
	suite.SetEnv("CS_KEY", "value")

	// Execute command with output to non-existent directory
	err := suite.ExecuteCommand(
		"template",
		"--api-url", suite.APIUrl(),
		"--config-name", "test",
		"--schema-id", "test",
		"test.go.tpl:nonexistent/dir/test1.out",
	)

	// Should fail due to missing output directory
	if err == nil {
		t.Fatal("Expected error for missing output directory, but command succeeded")
	}

	// Verify meaningful error message
	if err.Error() == "" {
		t.Error("Error message should not be empty")
	}
}

// Table-driven test for various CLI flag combinations
func TestCLI_Flags_Combinations(t *testing.T) {
	testCases := []struct {
		name        string
		args        []string
		expectError bool
		description string
	}{
		{
			name: "minimal_flags",
			args: []string{
				"template",
				"--api-url", "PLACEHOLDER",
				"--config-name", "test",
				"--schema-id", "test",
				"test.go.tpl:output.txt",
			},
			expectError: false,
			description: "Minimal required flags should work",
		},
		{
			name: "missing_api_url",
			args: []string{
				"template",
				"--config-name", "test",
				"--schema-id", "test",
				"test.go.tpl:output.txt",
			},
			expectError: true,
			description: "Missing API URL should fail",
		},
		{
			name: "missing_config_name",
			args: []string{
				"template",
				"--api-url", "PLACEHOLDER",
				"--schema-id", "test",
				"test.go.tpl:output.txt",
			},
			expectError: true,
			description: "Missing config name should fail",
		},
		{
			name: "missing_schema_id",
			args: []string{
				"template",
				"--api-url", "PLACEHOLDER",
				"--config-name", "test",
				"test.go.tpl:output.txt",
			},
			expectError: true,
			description: "Missing schema ID should fail",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			suite := NewTestSuite(t)

			// Create template file
			suite.WriteFile("test.go.tpl", DefaultTemplate)
			suite.SetEnv("CS_KEY", "value")

			// Replace placeholder with actual API URL
			args := make([]string, len(tc.args))
			for i, arg := range tc.args {
				if arg == "PLACEHOLDER" {
					args[i] = suite.APIUrl()
				} else {
					args[i] = arg
				}
			}

			// Execute command
			err := suite.ExecuteCommand(args...)

			// Check expected result
			if tc.expectError && err == nil {
				t.Fatalf("%s: expected error but command succeeded", tc.description)
			}
			if !tc.expectError && err != nil {
				t.Fatalf("%s: expected success but command failed: %v", tc.description, err)
			}
		})
	}
}
