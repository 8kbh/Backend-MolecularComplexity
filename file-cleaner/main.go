package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	// Parse command-line arguments
	var dir string
	var delaySec int
	flag.StringVar(&dir, "dir", "./upload", "Directory to watch (required)")
	flag.IntVar(&delaySec, "delay", 3600, "Delay in seconds before deleting files (default: 3600 = 1 hour)")
	flag.Parse()

	// Validate arguments
	if dir == "" {
		log.Fatal("Error: -dir cannot be empty")
	}
	if delaySec <= 0 {
		log.Fatal("Error: -delay must be a positive integer")
	}

	watchDir := dir
	cleanupDelay := time.Duration(delaySec) * time.Second

	log.Printf("Watching directory: %s", watchDir)
	log.Printf("File expiration delay: %v (%d seconds)", cleanupDelay, delaySec)
	log.Println("Press Ctrl+C to stop")

	// Ensure watch directory exists
	if err := os.MkdirAll(watchDir, 0755); err != nil {
		log.Fatal("Failed to create watch directory:", err)
	}

	// Start file cleanup goroutine
	go cleanupExpiredFiles(watchDir, cleanupDelay)

	// Wait for interrupt signal to gracefully shut down
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan // Block here until signal is received

	log.Println("Shutting down...")
}

// cleanupExpiredFiles periodically checks for expired files
func cleanupExpiredFiles(dir string, delay time.Duration) {
	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()

	for range ticker.C {
		// Get current time for comparison
		now := time.Now()

		// Walk through all files in directory
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return filepath.SkipDir
			}

			// Skip directories
			if info.IsDir() {
				return nil
			}

			// Calculate age of file
			age := now.Sub(info.ModTime())

			// Delete if older than delay
			if age >= delay {
				if err := os.Remove(path); err != nil {
					log.Printf("Failed to delete %s: %v", path, err)
				} else {
					log.Printf("Deleted expired file: %s (age: %v)", path, age)
				}
			}
			return nil
		})

		if err != nil {
			log.Printf("Error walking directory: %v", err)
		}
	}
}
