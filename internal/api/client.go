package api

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"

	"example.com/config-sidecar/internal/log"
)

type Client struct {
	baseURL string
	logger  *log.Logger
}

func NewClient(baseURL string, logger *log.Logger) *Client {
	return &Client{baseURL: baseURL, logger: logger}
}

type ConfigResponse struct {
	ConfigName string                 `json:"configName"`
	SchemaId   string                 `json:"schemaId"`
	Version    json.Number            `json:"version"`
	Config     map[string]interface{} `json:"config"`
}

func (c *Client) FetchConfig(name, version, schemaId string) (*ConfigResponse, error) {
	encodedSchemaId := url.QueryEscape(schemaId)
	url := fmt.Sprintf("%s/config/%s/%s?schemaId=%s", c.baseURL, name, version, encodedSchemaId)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		// Try to parse error details from body
		var apiErr map[string]interface{}
		msg := fmt.Sprintf("non-OK HTTP status: %d", resp.StatusCode)
		if len(body) > 0 {
			if err := json.Unmarshal(body, &apiErr); err == nil {
				if detail, ok := apiErr["error"]; ok {
					msg = fmt.Sprintf("API error: %v", detail)
				} else if detail, ok := apiErr["message"]; ok {
					msg = fmt.Sprintf("API error: %v", detail)
				} else {
					msg = fmt.Sprintf("API error: %s", string(body))
				}
			} else {
				msg = fmt.Sprintf("API error: %s", string(body))
			}
		}
		return nil, fmt.Errorf("%s", msg)
	}
	var cfg ConfigResponse
	if err := json.Unmarshal(body, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return &cfg, nil
}
