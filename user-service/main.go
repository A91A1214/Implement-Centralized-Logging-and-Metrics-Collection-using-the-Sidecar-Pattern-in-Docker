package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type LogEntry struct {
	Level     string `json:"level"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

var (
	requestCount int
	mu           sync.Mutex
	logFile      *os.File
)

func init() {
	var err error
	logPath := "/var/log/app/app.log"
	// Ensure directory exists for local testing if not in docker
	// os.MkdirAll("/var/log/app", 0755) 
	logFile, err = os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Warning: could not open log file: %v\n", err)
	}
}

func writeLog(level, message string) {
	if logFile == nil {
		return
	}
	entry := LogEntry{
		Level:     level,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	data, _ := json.Marshal(entry)
	logFile.WriteString(string(data) + "\n")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeLog("info", "Health check called")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	count := requestCount
	mu.Unlock()

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "# HELP http_requests_total The total number of HTTP requests.\n")
	fmt.Fprintf(w, "# TYPE http_requests_total counter\n")
	fmt.Fprintf(w, "http_requests_total{method=\"GET\",path=\"/\"} %d\n", count)
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	requestCount++
	mu.Unlock()
	writeLog("info", "Request received on /")
	w.Write([]byte("Hello from " + os.Getenv("SERVICE_NAME")))
}

func main() {
	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "user-service"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/metrics", metricsHandler)
	http.HandleFunc("/", mainHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	fmt.Printf("Starting %s on port %s...\n", serviceName, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
