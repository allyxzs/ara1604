package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "agente": "ara1604", "porta": 16040})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, demoResult()) })
	mux.HandleFunc("/api/balance", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost { http.Error(w, "POST only", 405); return }
		var in Input
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			w.WriteHeader(400); writeJSON(w, map[string]any{"error": err.Error()}); return
		}
		out, err := analyze(in)
		if err != nil { w.WriteHeader(400); writeJSON(w, map[string]any{"error": err.Error()}); return }
		writeJSON(w, out)
	})
	return mux
}

func serve() error {
	fmt.Println("ARA 1604 at http://127.0.0.1:16040")
	return http.ListenAndServe("127.0.0.1:16040", handler())
}
