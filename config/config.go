package config

import "os"

type Config struct {
	DBPath       string
	MaxOpenConns int
	Addr         string
}

func Load() (Config, error) {
	if err := os.MkdirAll("data", 0755); err != nil {
		return Config{}, err
	}
	return Config{DBPath: "data/pg002.db", MaxOpenConns: 1, Addr: "127.0.0.1:8080"}, nil
}
