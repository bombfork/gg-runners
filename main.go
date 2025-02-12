package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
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

	// Decode the JSON payload
	var payload WorkflowJobQueuedPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Failed to decode JSON", http.StatusBadRequest)
		return
	}

	// Log the entire payload in a human-readable format
	payloadJSON, _ := json.MarshalIndent(payload, "", "  ")
	log.Printf("Received webhook payload: %s\n", string(payloadJSON))

	// Check if the event is a workflow job queued event
	if payload.Action == "queued" {
    msg, _ := json.MarshalIndent(payload.WorkflowJob, "", "  ")
		log.Printf("Received workflow job queued event: %s\n", msg)
		// Handle the queued event (e.g., trigger another process, log it, etc.)
	} else {
		log.Printf("Received event: %s.\n", payload.Action)
	}

	// Respond with a success message
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "Webhook received successfully")
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

func main() {
	// Set up the HTTP server and routes
	http.HandleFunc("/", webhookHandler)
	http.HandleFunc("/health", healthCheckHandler)

	// Create a server instance
	server := &http.Server{
		Addr:         ":4444", // Change to your desired port
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel to listen for OS signals for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// WaitGroup to manage goroutines
	var wg sync.WaitGroup

	// Start the server in a goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		log.Printf("Starting HTTPS server on port %s...\n", server.Addr)
		if err := server.ListenAndServeTLS("server.crt", "server.key"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServeTLS failed: %v\n", err)
		}
	}()

	// Wait for shutdown signal
	<-quit
	log.Println("Shutting down server...")

	// Create a context with a timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown the server gracefully
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v\n", err)
	}

	log.Println("Server exited gracefully")
	wg.Wait() // Wait for all goroutines to finish
}
