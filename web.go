package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
)

//go:embed web/page.html
var pageHTML string

const port = 12080

func mustJSON(b []byte, v any) {
	if err := json.Unmarshal(b, v); err != nil {
		panic(err)
	}
}

func handler() http.Handler {
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]any{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(pageHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1208", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		var in Input
		mustJSON([]byte(demoJSON), &in)
		res, _ := automate(in)
		res["input"] = in
		writeJSON(w, 200, res)
	})
	mux.HandleFunc("/api/automate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]any{"error": "POST only"})
			return
		}
		var in Input
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1_000_000)).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		res, err := automate(in)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}
