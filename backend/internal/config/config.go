package config

import (
	"os"
)

type Config struct {
	ServerPort   string
	DatabasePath string
}

func Load() Config {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "bills.db"
	}

	return Config{
		ServerPort:   port,
		DatabasePath: dbPath,
	}
}
