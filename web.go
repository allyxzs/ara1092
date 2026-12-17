package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type mapRequest struct {
	Neighborhoods []Neighborhood `json:"neighborhoods"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1092", "porta": 10920})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := MapAtlas(DemoNeighborhoods())
		writeJSON(w, 200, s)
	})
	mux.HandleFunc("/api/map", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var req mapRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		s, err := MapAtlas(req.Neighborhoods)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s)
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1092 Sanitation Atlas at http://127.0.0.1:10920")
	return http.ListenAndServe("127.0.0.1:10920", handler())
}
