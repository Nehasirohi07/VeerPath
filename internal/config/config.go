package config

import "os"

type Config struct {
	Port string
}

func Load() Config {
	port := os.Getenv("PORT")

	if port == "" {
		port = "1107"
	}

	return Config{
		Port: port,
	}
}
