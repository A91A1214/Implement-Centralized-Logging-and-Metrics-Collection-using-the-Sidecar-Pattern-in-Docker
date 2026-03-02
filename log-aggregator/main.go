package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type LogEntry struct {
	Level       string `json:"level"`
	Message     string `json:"message"`
	Timestamp   string `json:"timestamp"`
	ServiceName string `json:"service_name"`
	Environment string `json:"environment"`
}

var (
	logs []LogEntry
	mu   sync.Mutex
)

func logsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var entry LogEntry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		mu.Lock()
		logs = append(logs, entry)
		// Keep only last 10
		if len(logs) > 10 {
			logs = logs[len(logs)-10:]
		}
		mu.Unlock()

		fmt.Printf("[%s] %s: %s\n", entry.Level, entry.ServiceName, entry.Message)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	if r.Method == http.MethodGet {
		mu.Lock()
		data, _ := json.Marshal(logs)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/logs", logsHandler)
	port := "8080"
	fmt.Printf("Log Aggregator listening on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
