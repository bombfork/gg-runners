package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/thomasnemer/gg-runners/internal/routes"
)

func Run(port int, crt, key string) error {
	// Create a server instance
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		WriteTimeout: 1 * time.Second,
		ReadTimeout:  1 * time.Second,
		IdleTimeout:  5 * time.Second,
	}

	// Init routes
	routes.Init()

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
		if err := server.ListenAndServeTLS(crt, key); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
			return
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
		return err
	}

	log.Println("Server exited gracefully")
	wg.Wait() // Wait for all goroutines to finish
	return nil
}
