package routes

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/bombfork/gg-runners/internal/jobs"
	"github.com/bombfork/gg-runners/internal/webhooks"
)

func webhookHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the request method is POST
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Decode the JSON payload
	var payload webhooks.WorkflowJobQueuedPayload
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		http.Error(w, "Failed to decode JSON", http.StatusBadRequest)
		return
	}

	// Check if the event is a workflow job queued event
	if payload.Action == "queued" {
		jobs.Enqueue(jobs.Job{
			Id:             payload.WorkflowJob.Id,
			RunId:          payload.WorkflowJob.RunID,
			RepositoryName: payload.Repository.Name,
			HtmlUrl:        payload.WorkflowJob.HtmlUrl,
			Labels:         payload.WorkflowJob.Labels,
		})
	} else {
		log.Printf("Received event: %s.\n", payload.Action)
	}

	// Respond with a success message
	w.WriteHeader(http.StatusOK)
	if _, err := fmt.Fprintln(w, "Webhook received successfully"); err != nil {
		log.Printf("Error writing response: %v\n", err)
	}
}
