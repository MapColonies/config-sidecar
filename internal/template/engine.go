package template

import (
	"bytes"
	"fmt"
	"os"
	"text/template"

	"example.com/config-sidecar/internal/log"
	"github.com/Masterminds/sprig/v3"
)

type Engine struct {
	path   string
	logger *log.Logger
}

func NewEngine(path string, logger *log.Logger) *Engine {
	return &Engine{path: path, logger: logger}
}

func (e *Engine) Render(data map[string]interface{}) (string, error) {
	tmplBytes, err := os.ReadFile(e.path)
	if err != nil {
		return "", fmt.Errorf("failed to read template file: %w", err)
	}
	tmpl, err := template.New("config").Option("missingkey=error").Funcs(sprig.TxtFuncMap()).Parse(string(tmplBytes))
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	return buf.String(), nil
}
