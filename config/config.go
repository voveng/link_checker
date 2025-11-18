package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port string `yaml:"port"`
	} `yaml:"server"`
	Storage struct {
		FilePath string `yaml:"file_path"`
	} `yaml:"storage"`
}

func LoadConfig(path string) (*Config, error) {
	log.Printf("Loading configuration from file: %s", path)
	var cfg Config

	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Error reading config file %s: %v", path, err)
		return nil, err
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Printf("Error unmarshaling config file %s: %v", path, err)
		return nil, err
	}

	log.Printf("Configuration loaded successfully - Port: %s, File Path: %s", cfg.Server.Port, cfg.Storage.FilePath)
	return &cfg, nil
}