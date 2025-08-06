package cmd

import (
	"fmt"
	"os"
	"strings"

	"example.com/config-sidecar/internal/log"
	"example.com/config-sidecar/internal/sidecar"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/xeipuuv/gojsonschema"
)

// TemplateConfig holds configuration for template command
type TemplateConfig struct {
	ConfigName    string
	Version       string
	SchemaId      string
	TemplatePaths []string
	OutputPaths   []string
	ApiURL        string
}

// NewTemplateCommand creates a new template command with isolated state
func NewTemplateCommand(rootConfig *CommandConfig) *cobra.Command {
	config := &TemplateConfig{}

	templateCmd := &cobra.Command{
		Use:   "template",
		Short: "Render a config template using options and config file.",
		RunE: func(cmd *cobra.Command, args []string) error {
			v := viper.New()
			var configMap map[string]interface{}
			if rootConfig.CfgFile != "" {
				v.SetConfigFile(rootConfig.CfgFile)
				if err := v.ReadInConfig(); err != nil {
					logger := sidecar.GetLogger(rootConfig.LogFormat, rootConfig.LogLevel)
					logger.Errorf("Error reading config file: %v", err)
					return fmt.Errorf("error reading config file: %v", err)
				}
				v.AutomaticEnv()
				_ = v.BindPFlag("config-name", cmd.Flags().Lookup("config-name"))
				_ = v.BindPFlag("version", cmd.Flags().Lookup("version"))
				_ = v.BindPFlag("schema-id", cmd.Flags().Lookup("schema-id"))
				_ = v.BindPFlag("api-url", cmd.Flags().Lookup("api-url"))
				_ = v.BindPFlag("log-format", cmd.Flags().Lookup("log-format"))
				_ = v.BindPFlag("log-level", cmd.Flags().Lookup("log-level"))
				configMap = map[string]interface{}{}
				if err := v.Unmarshal(&configMap); err != nil {
					logger := sidecar.GetLogger(rootConfig.LogFormat, rootConfig.LogLevel)
					logger.Errorf("Failed to unmarshal config: %v", err)
					return fmt.Errorf("failed to unmarshal config: %v", err)
				}
			} else {
				// No config file: build configMap from CLI flags and positional args
				configMap = map[string]interface{}{}
				if val, _ := cmd.Flags().GetString("config-name"); val != "" {
					configMap["config-name"] = val
				}
				if val, _ := cmd.Flags().GetString("version"); val != "" {
					configMap["version"] = val
				}
				if val, _ := cmd.Flags().GetString("schema-id"); val != "" {
					configMap["schema-id"] = val
				}
				if val, _ := cmd.Flags().GetString("api-url"); val != "" {
					configMap["api-url"] = val
				}
				if val, _ := cmd.Flags().GetString("log-format"); val != "" {
					configMap["log-format"] = val
				} else {
					configMap["log-format"] = "pretty"
				}
				if val, _ := cmd.Flags().GetString("log-level"); val != "" {
					configMap["log-level"] = val
				} else {
					configMap["log-level"] = "info"
				}
				// Parse positional args as template:output pairs
				templates := []map[string]interface{}{}
				for _, arg := range args {
					parts := strings.SplitN(arg, ":", 2)
					if len(parts) != 2 {
						return fmt.Errorf("invalid template/output pair: %s", arg)
					}
					templates = append(templates, map[string]interface{}{
						"template": parts[0],
						"output":   parts[1],
					})
				}
				configMap["templates"] = templates
			}
			schemaLoader := gojsonschema.NewBytesLoader(embeddedSchema)
			docLoader := gojsonschema.NewGoLoader(configMap)
			result, err := gojsonschema.Validate(schemaLoader, docLoader)
			if err != nil {
				logger := sidecar.GetLogger(rootConfig.LogFormat, rootConfig.LogLevel)
				logger.Errorf("Schema validation error: %v", err)
				return fmt.Errorf("schema validation error: %v", err)
			}
			if !result.Valid() {
				logger := sidecar.GetLogger(rootConfig.LogFormat, rootConfig.LogLevel)
				logger.Errorf("Config validation failed:")
				for _, e := range result.Errors() {
					logger.Errorf("%s", e.String())
				}
				return fmt.Errorf("config validation failed")
			}

			var logger *log.Logger
			var apiURL string
			if rootConfig.CfgFile != "" {
				logger = sidecar.GetLogger(v.GetString("log-format"), v.GetString("log-level"))
				apiURL = v.GetString("api-url")
			} else {
				logger = sidecar.GetLogger(configMap["log-format"].(string), configMap["log-level"].(string))
				apiURL, _ = configMap["api-url"].(string)
			}
			if !(len(apiURL) >= 4 && (apiURL[:4] == "http" || (len(apiURL) >= 5 && apiURL[:5] == "https"))) {
				logger.Errorf("--api-url must start with http or https")
				return fmt.Errorf("--api-url must start with http or https")
			}
			// Multi-template/output support: merge config and CLI sources
			// Config file example:
			// templates:
			//   - template: "path/to/template1.tpl"
			//     output: "out1.yaml"
			//   - template: "path/to/template2.tpl"
			//     output: "out2.yaml"
			templateOutputs := []sidecar.TemplateOutput{}
			if templatesRaw, ok := configMap["templates"]; ok {
				switch templates := templatesRaw.(type) {
				case []map[string]interface{}:
					for _, tMap := range templates {
						tpl, tplOk := tMap["template"].(string)
						out, outOk := tMap["output"].(string)
						if tplOk && outOk {
							templateOutputs = append(templateOutputs, sidecar.TemplateOutput{
								TemplatePath: tpl,
								OutputPath:   out,
							})
						}
					}
				case []interface{}:
					for _, t := range templates {
						if tMap, ok := t.(map[string]interface{}); ok {
							tpl, tplOk := tMap["template"].(string)
							out, outOk := tMap["output"].(string)
							if tplOk && outOk {
								templateOutputs = append(templateOutputs, sidecar.TemplateOutput{
									TemplatePath: tpl,
									OutputPath:   out,
								})
							}
						}
					}
				}
			}
			// CLI flags override/add to config
			cliTemplatePaths := v.GetStringSlice("template")
			cliOutputPaths := v.GetStringSlice("output")
			if len(cliTemplatePaths) > 0 {
				if len(cliTemplatePaths) != len(cliOutputPaths) {
					logger.Errorf("Number of --template and --output flags must match")
					return fmt.Errorf("number of --template and --output flags must match")
				}
				for i, templatePath := range cliTemplatePaths {
					templateOutputs = append(templateOutputs, sidecar.TemplateOutput{
						TemplatePath: templatePath,
						OutputPath:   cliOutputPaths[i],
					})
				}
			}
			if len(templateOutputs) == 0 {
				logger.Errorf("At least one template/output pair must be provided via CLI or config")
				return fmt.Errorf("at least one template/output pair must be provided via CLI or config")
			}
			// Validate files and output dirs
			for _, pair := range templateOutputs {
				if fi, err := os.Stat(pair.TemplatePath); err != nil || fi.IsDir() {
					logger.Errorf("Template file does not exist or is a directory: %s", pair.TemplatePath)
					return fmt.Errorf("template file does not exist or is a directory: %s", pair.TemplatePath)
				}
				outDir := ""
				for j := len(pair.OutputPath) - 1; j >= 0; j-- {
					if pair.OutputPath[j] == '/' {
						outDir = pair.OutputPath[:j]
						break
					}
				}
				if outDir != "" {
					if _, err := os.Stat(outDir); err != nil {
						logger.Errorf("Output directory does not exist: %s", outDir)
						return fmt.Errorf("output directory does not exist: %s", outDir)
					}
				}
			}
			var logFormat, logLevel, configNameOpt, versionOpt, schemaIdOpt string
			if rootConfig.CfgFile != "" {
				logFormat = v.GetString("log-format")
				logLevel = v.GetString("log-level")
				configNameOpt = v.GetString("config-name")
				versionOpt = v.GetString("version")
				schemaIdOpt = v.GetString("schema-id")
			} else {
				logFormat = configMap["log-format"].(string)
				logLevel = configMap["log-level"].(string)

				// Safe string conversion with nil checking
				if val, ok := configMap["config-name"].(string); ok {
					configNameOpt = val
				}
				if val, ok := configMap["version"].(string); ok {
					versionOpt = val
				}
				if val, ok := configMap["schema-id"].(string); ok {
					schemaIdOpt = val
				}
			}
			// Validate required fields for CLI-only mode
			if rootConfig.CfgFile == "" {
				// When using CLI flags only, certain fields are required
				if configNameOpt == "" {
					logger.Errorf("--config-name is required when not using a config file")
					return fmt.Errorf("--config-name is required when not using a config file")
				}
				if schemaIdOpt == "" {
					logger.Errorf("--schema-id is required when not using a config file")
					return fmt.Errorf("--schema-id is required when not using a config file")
				}
			}

			validFormats := map[string]bool{"pretty": true, "json": true}
			if !validFormats[logFormat] {
				logger.Errorf("--log-format must be 'pretty' or 'json'")
				return fmt.Errorf("--log-format must be 'pretty' or 'json'")
			}
			validLevels := map[string]bool{"debug": true, "info": true, "error": true, "fatal": true}
			if !validLevels[logLevel] {
				logger.Errorf("--log-level must be one of: debug, info, error, fatal")
				return fmt.Errorf("--log-level must be one of: debug, info, error, fatal")
			}
			opts := sidecar.Options{
				ConfigName:      configNameOpt,
				Version:         versionOpt,
				SchemaId:        schemaIdOpt,
				ApiURL:          apiURL,
				LogFormat:       logFormat,
				LogLevel:        logLevel,
				TemplateOutputs: templateOutputs,
			}
			if err := sidecar.RunWithLogger(opts, logger); err != nil {
				logger.Errorf("%v", err)
				return err
			}
			return nil
		},
	}

	// Add flags with isolated state
	templateCmd.Flags().StringVar(&rootConfig.CfgFile, "config", "", "Path to config file (yaml/toml/json)")
	templateCmd.Flags().StringVar(&config.ConfigName, "config-name", "", "Name of the config to fetch")
	templateCmd.Flags().StringVar(&config.Version, "version", "latest", "Version of the config (default: latest)")
	templateCmd.Flags().StringVar(&config.SchemaId, "schema-id", "", "Schema ID for the config")
	templateCmd.Flags().StringVar(&config.ApiURL, "api-url", "http://localhost:8080/api", "Config API base URL")

	return templateCmd
}
