package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type LogEntry struct {
	Level       string `json:"level"`
	Message     string `json:"message"`
	Timestamp   string `json:"timestamp"`
	ServiceName string `json:"service_name"`
	Environment string `json:"environment"`
}

func main() {
	logPath := "/var/log/app/app.log"
	aggregatorURL := os.Getenv("LOG_AGGREGATOR_URL")
	serviceName := os.Getenv("SERVICE_NAME")
	environment := os.Getenv("ENVIRONMENT")

	if aggregatorURL == "" {
		log.Fatal("LOG_AGGREGATOR_URL is not set")
	}

	fmt.Printf("Logging sidecar started for %s in %s environment...\n", serviceName, environment)

	// Wait for log file to be created
	for {
		if _, err := os.Stat(logPath); err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}

	file, err := os.Open(logPath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	// Move to end of file to start tailing
	file.Seek(0, io.SeekEnd)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				time.Sleep(500 * time.Millisecond)
				continue
			}
			log.Printf("Error reading line: %v", err)
			continue
		}

		var entry LogEntry
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			log.Printf("Error parsing JSON: %v, Line: %s", err, line)
			continue
		}

		entry.ServiceName = serviceName
		entry.Environment = environment

		data, _ := json.Marshal(entry)
		resp, err := http.Post(aggregatorURL, "application/json", bytes.NewBuffer(data))
		if err != nil {
			log.Printf("Error forwarding log: %v", err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusAccepted {
			fmt.Printf("Forwarded log: %s\n", entry.Message)
		} else {
			log.Printf("Aggregator rejected log with status: %d", resp.StatusCode)
		}
	}
}
