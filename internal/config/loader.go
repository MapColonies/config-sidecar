package config

import (
	"example.com/config-sidecar/internal/api"
	"example.com/config-sidecar/internal/log"
)

type Loader struct {
	cfg    *api.ConfigResponse
	logger *log.Logger
}

func NewLoader(cfg *api.ConfigResponse, logger *log.Logger) *Loader {
	return &Loader{cfg: cfg, logger: logger}
}

func (l *Loader) GetData() map[string]interface{} {
	return l.cfg.Config
}
