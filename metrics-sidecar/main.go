package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	appMetricsURL string
	serviceName   string
	environment   string
	cacheMetrics  string
)

func scrapeMetrics() {
	for {
		resp, err := http.Get(appMetricsURL)
		if err != nil {
			log.Printf("Error scraping app metrics: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Printf("Error reading app metrics: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}

		lines := strings.Split(string(body), "\n")
		var enrichedLines []string
		labels := fmt.Sprintf("service_name=\"%s\",environment=\"%s\"", serviceName, environment)

		for _, line := range lines {
			if line == "" || strings.HasPrefix(line, "#") {
				enrichedLines = append(enrichedLines, line)
				continue
			}

			// Simple enrichment: inject labels into {}
			if strings.Contains(line, "{") {
				line = strings.Replace(line, "{", "{"+labels+",", 1)
			} else {
				// No existing labels
				parts := strings.SplitN(line, " ", 2)
				if len(parts) == 2 {
					line = fmt.Sprintf("%s{%s} %s", parts[0], labels, parts[1])
				}
			}
			enrichedLines = append(enrichedLines, line)
		}

		cacheMetrics = strings.Join(enrichedLines, "\n")
		time.Sleep(15 * time.Second)
	}
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(cacheMetrics))
}

func main() {
	appMetricsURL = os.Getenv("APP_METRICS_URL")
	serviceName = os.Getenv("SERVICE_NAME")
	environment = os.Getenv("ENVIRONMENT")
	port := os.Getenv("PORT")
	if port == "" {
		port = "9100"
	}

	if appMetricsURL == "" {
		log.Fatal("APP_METRICS_URL is not set")
	}

	fmt.Printf("Metrics sidecar started for %s (scraping %s)...\n", serviceName, appMetricsURL)

	go scrapeMetrics()

	http.HandleFunc("/metrics", metricsHandler)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
