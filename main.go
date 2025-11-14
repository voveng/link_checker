package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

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
	storage := storage.NewFileStorage(cfg.Storage.FilePath)
	service := service.NewCheckerService(storage)
	handler := handler.NewHandler(service)
	r := mux.NewRouter()
	r.HandleFunc("/check", handler.CheckLinksHandler).Methods("POST")
	r.HandleFunc("/status/{id}", handler.GetStatusHandler).Methods("GET")

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}
	go func() {
		fmt.Printf("Server starting on :%s\n", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server failed to start: %v\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("\nShutting down server...")
}
