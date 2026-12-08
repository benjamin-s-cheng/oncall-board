package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	pages, err := LoadDir("data")
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) > 1 {
		answer := Ask(strings.Join(os.Args[1:], " "), pages)
		fmt.Println(answer.Reply)
		if answer.Source != "" {
			fmt.Println("-", answer.Source)
		}
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "service": "oncall-board"})
	})
	mux.HandleFunc("POST /ask", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Question string `json:"question"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Question) == "" {
			http.Error(w, `{"error":"question is required"}`, http.StatusBadRequest)
			return
		}
		writeJSON(w, Ask(body.Question, pages))
	})
	addr := ":8400"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Printf("oncall-board listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
