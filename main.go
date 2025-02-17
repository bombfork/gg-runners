package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type Sender struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type Owner struct {
	Login string `json:"login"`
	Type  string `json:"type"`
}

type Repository struct {
	AllowForking  bool     `json:"allow_forking"`
	ArchiveUrl    string   `json:"archive_url"`
	Archived      bool     `json:"archived"`
	DefaultBranch string   `json:"default_branch"`
	Name          string   `json:"name"`
	Owner         Owner    `json:"owner"`
	Topics        []string `json:"topics"`
	Visibility    string   `json:"visibility"`
}

type WorkflowJob struct {
	CheckRunUrl     string    `json:"chek_run_url"`
	CompletedAt     time.Time `json:"Completed_at"`
	Conclusion      string    `json:"conclusion"`
	CreatedAt       time.Time `json:"created_at"`
	HeadBranch      string    `json:"head_branch"`
	HeadSHA         string    `json:"head_sha"`
	HtmlUrl         string    `json:"html_url"`
	Id              int       `json:"id"`
	Labels          []string  `json:"labels"`
	Name            string    `json:"name"`
	RunAttempt      int       `json:"run_attempt"`
	RunID           int       `json:"run_id"`
	RunUrl          string    `json:"run_url"`
	RunnerGroupId   int       `json:"runner_group_id"`
	RunnerGroupName string    `json:"runner_group_name"`
	RunnerId        int       `json:"runner_id"`
	RunnerName      string    `json:"runner_name"`
	StartedAt       time.Time `json:"started_at"`
	Status          string    `json:"status"`
	Steps           []string  `json:"steps"`
	Url             string    `json:"url"`
	WorkflowName    string    `json:"workflow_name"`
}

type WorkflowJobQueuedPayload struct {
	Action      string      `json:"action"`
	Repository  Repository  `json:"repository"`
	Sender      Sender      `json:"sender"`
	WorkflowJob WorkflowJob `json:"workflow_job"`
}

func createRunner(pool *RunnerPool) error {
	if pool.CurrentRunners < pool.MaxRunners {
		pool.CurrentRunners += 1
		log.Printf("Creating a runner on pool %s, %d rooms left", pool.Name, pool.MaxRunners - pool.CurrentRunners)
		return nil
	} else {
		return errors.New("No room left in pool")
	}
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

	// Check if the event is a workflow job queued event
	if payload.Action == "queued" {
		err := createRunner(&pool)
		if err != nil {
			log.Fatal(err)
		}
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

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

type Runner struct {
	Type   string
	Memory uint8
	Cpu    uint8
}

type Schedule struct {
	OnDays  string
	OnHours string
}

type RunnerPool struct {
	Name           string
	RunnerTypes    map[uint]Runner
	Schedules      []Schedule
	MinRunners     uint
	MaxRunners     uint
	CurrentRunners uint
}

var (
	sched = Schedule{
		OnDays:  "1-5",
		OnHours: "0-24",
	}

	runnerS = Runner{
		Type:   "S",
		Memory: 1,
		Cpu:    1,
	}

	runnerL = Runner{
		Type:   "L",
		Memory: 2,
		Cpu:    2,
	}

	pool = RunnerPool{
		Name: "runners",
		RunnerTypes: map[uint]Runner{
			1: runnerS,
			2: runnerL,
		},
		Schedules: []Schedule{
			sched,
		},
		MinRunners:     0,
		MaxRunners:     1,
		CurrentRunners: 0,
	}
)

func main() {
	// Init pools
	http.HandleFunc("/webhooks", webhookHandler)
	http.HandleFunc("/health", healthCheckHandler)
	http.HandleFunc("/metrics", metricsHandler)

	// Create a server instance
	server := &http.Server{
		Addr:         ":4444", // Change to your desired port
		WriteTimeout: 1 * time.Second,
		ReadTimeout:  1 * time.Second,
		IdleTimeout:  5 * time.Second,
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
