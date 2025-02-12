package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Define a struct to hold the incoming GitHub webhook data for workflow job queued events
type WorkflowJobQueuedPayload struct {
	Action      string `json:"action"`
	WorkflowJob struct {
		Id         int    `json:"id"`
		RunID      int    `json:"run_id"`
		HeadSHA    string `json:"head_sha"`
		Status     string `json:"status"`
		Conclusion string `json:"conclusion"`
		Name       string `json:"name"`
		// Add other fields as necessary
	} `json:"workflow_job"`
}

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the request method is POST
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

  fmt.Printf("%v", r)

	// Decode the JSON payload
	var payload WorkflowJobQueuedPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Failed to decode JSON", http.StatusBadRequest)
		return
	}

	// Check if the event is a workflow job queued event
	if payload.Action == "queued" {
		log.Printf("Received workflow job queued event: %+v\n", payload.WorkflowJob)
		// Handle the queued event (e.g., trigger another process, log it, etc.)
	} else {
		log.Printf("Received event: %s, but not a workflow job queued event.\n", payload.Action)
	}

	// Respond with a success message
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Webhook received successfully")
}

func main() {
	// Set up the HTTP server and route
	http.HandleFunc("/", webhookHandler)

	// Start the HTTPS server
	port := "4444" // Change to your desired port
	log.Printf("Starting HTTPS server on port %s...\n", port)
	if err := http.ListenAndServeTLS(":"+port, "server.crt", "server.key", nil); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}
