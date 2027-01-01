package main

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type config struct {
	maxGames int
	addr     string
	ttl      time.Duration
}

func loadConfig() (config, error) {
	c := config{maxGames: 10000, addr: os.Getenv("ADDR"), ttl: time.Hour}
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
	if raw := os.Getenv("MAX_ACTIVE_GAMES"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return config{}, errors.New("MAX_ACTIVE_GAMES must be a positive integer")
		}
		c.maxGames = n
	}
	return c, nil
}
