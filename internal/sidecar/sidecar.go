package sidecar

import (
	"fmt"
	"os"

	"example.com/config-sidecar/internal/api"
	"example.com/config-sidecar/internal/config"
	"example.com/config-sidecar/internal/log"
	"example.com/config-sidecar/internal/template"
)

type TemplateOutput struct {
	TemplatePath string
	OutputPath   string
}

type Options struct {
	ConfigName      string
	Version         string
	SchemaId        string
	ApiURL          string
	LogFormat       string
	LogLevel        string
	TemplateOutputs []TemplateOutput
}

func GetLogger(format, level string) *log.Logger {
	return log.New(format, level)
}

func RunWithLogger(opts Options, logger *log.Logger) error {
	logger.Debugf("Starting RunWithLogger with options: %+v", opts)
	client := api.NewClient(opts.ApiURL, logger)
	logger.Debugf("Created API client for baseURL: %s", opts.ApiURL)
	cfg, err := client.FetchConfig(opts.ConfigName, opts.Version, opts.SchemaId)
	if err != nil {
		logger.Debugf("FetchConfig failed: %v", err)
		return fmt.Errorf("failed to fetch config: %w", err)
	}

	loader := config.NewLoader(cfg, logger)
	logger.Debugf("Loaded config: %+v", cfg)
	// Collect CS_ environment variables and inject under "env" key
	envMap := map[string]interface{}{}
	for _, env := range os.Environ() {
		if len(env) > 3 && env[:3] == "CS_" {
			eqIdx := -1
			for i := 3; i < len(env); i++ {
				if env[i] == '=' {
					eqIdx = i
					break
				}
			}
			if eqIdx > 3 {
				key := env[:eqIdx] // keep full env var name, e.g., CS_AVI
				value := env[eqIdx+1:]
				envMap[key] = value
			}
		}
	}
	data := map[string]interface{}{
		"config": loader.GetData(),
		"env":    envMap,
	}
	logger.Debugf("Loader data: %+v", data)

	for _, pair := range opts.TemplateOutputs {
		tmplEngine := template.NewEngine(pair.TemplatePath, logger)
		logger.Debugf("Created template engine for path: %s", pair.TemplatePath)

		output, err := tmplEngine.Render(data)
		if err != nil {
			logger.Debugf("Render failed for template %s: %v", pair.TemplatePath, err)
			return fmt.Errorf("failed to render template %s: %w", pair.TemplatePath, err)
		}

		if err := os.WriteFile(pair.OutputPath, []byte(output), 0644); err != nil {
			logger.Debugf("WriteFile failed for output %s: %v", pair.OutputPath, err)
			return fmt.Errorf("failed to write output file %s: %w", pair.OutputPath, err)
		}

		logger.Infof("Config file generated at %s", pair.OutputPath)
	}
	return nil
}

// Removed duplicate Run function
