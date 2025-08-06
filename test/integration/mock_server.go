package integration

import (
	"encoding/json"
	"net/http"
)

func StartMockServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"config-name": "test",
			"version":     "latest",
			"schema-id":   "test",
			"data": map[string]interface{}{
				"key": "value",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	mux.HandleFunc("/api/config/", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]interface{}{
			"configName": "test",
			"schemaId":   "test",
			"version":    1,
			"config": map[string]interface{}{
				"key": "value",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})
	server := &http.Server{Addr: addr, Handler: mux}
	go server.ListenAndServe()
	return server
}
