package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"checker/config"
	"checker/handler"
	"checker/service"
	"checker/storage"

	"github.com/gorilla/mux"
)

func main() {
	cfg, err := config.LoadConfig("config.yml")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Println("Creating storage and service instances")
	storage := storage.NewFileStorage(cfg.Storage.FilePath)
	service := service.NewCheckerService(storage)
	handler := handler.NewHandler(service)
	r := mux.NewRouter()
	r.HandleFunc("/check", handler.CheckLinksHandler).Methods("POST")
	r.HandleFunc("/status/{id}", handler.GetStatusHandler).Methods("GET")
	r.HandleFunc("/report", handler.GetReportHandler).Methods("GET")

	log.Println("Setting up HTTP server")
	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}
	log.Printf("Server configured to listen on %s", server.Addr)
	go func() {
		log.Printf("Server starting on :%s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server failed to start: %v", err)
		} else {
			log.Println("Server started successfully")
		}
	}()

	log.Println("Waiting for shutdown signal...")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("\nShutting down server...")
	fmt.Println("Waiting for background tasks to finish...")
	service.Wait()
	fmt.Println("All tasks completed.")

	log.Println("Saving state before shutdown")
	if err := service.SaveState(); err != nil {
		log.Printf("Error saving state before shutdown: %v", err)
	} else {
		log.Println("State saved successfully before shutdown")
	}

	log.Println("Shutting down HTTP server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	} else {
		log.Println("Server exited gracefully")
	}
}
