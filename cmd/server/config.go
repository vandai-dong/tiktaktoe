package main

import (
	"errors"
	"os"
	"time"
)

type config struct {
	addr string
	ttl  time.Duration
}

func loadConfig() (config, error) {
	c := config{addr: os.Getenv("ADDR"), ttl: time.Hour}
	if c.addr == "" {
		c.addr = "127.0.0.1:8080"
	}
	if raw := os.Getenv("GAME_TTL"); raw != "" {
		ttl, err := time.ParseDuration(raw)
		if err != nil || ttl <= 0 {
			return config{}, errors.New("GAME_TTL must be a positive duration")
		}
		c.ttl = ttl
	}
	return c, nil
}
