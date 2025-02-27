package routes

import "net/http"

func Init() {
	http.HandleFunc("/webhooks", webhookHandler)
	http.HandleFunc("/health", healthCheckHandler)
	http.HandleFunc("/metrics", metricsHandler)
}
