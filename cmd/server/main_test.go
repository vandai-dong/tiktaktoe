package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

type pipeListener struct {
	net.Conn
	accepted bool
	closed   chan struct{}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	if !l.accepted {
		l.accepted = true
		return l.Conn, nil
	}
	<-l.closed
	return nil, net.ErrClosed
}
func (l *pipeListener) Close() error   { close(l.closed); return nil }
func (l *pipeListener) Addr() net.Addr { return l.LocalAddr() }

func TestServerAndShutdown(t *testing.T) {
	t.Chdir("../..")
	t.Setenv("GAME_TTL", "-1s")
	if _, err := loadConfig(); err == nil {
		t.Fatal("negative ttl")
	}
	t.Setenv("GAME_TTL", "2h")
	t.Setenv("ADDR", "")
	c, err := loadConfig()
	if err != nil || c.ttl != 2*time.Hour || c.addr != "127.0.0.1:8080" {
		t.Fatal(c, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	client, server := net.Pipe()
	defer func() {
		if err := client.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := client.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- serve(ctx, &pipeListener{Conn: server, closed: make(chan struct{})}, c) }()
	if _, err := fmt.Fprint(client, "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(bufio.NewReader(client), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	data, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != 200 || !strings.Contains(string(data), "Tic-Tac-Glow") {
		t.Fatal(resp.Status, err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
}

func TestListenOverride(t *testing.T) {
	t.Setenv("ADDR", ":8080")
	t.Setenv("GAME_TTL", "")
	c, err := loadConfig()
	if err != nil || c.addr != ":8080" {
		t.Fatal(c, err)
	}
}

func TestCapacityConfig(t *testing.T) {
	t.Setenv("GAME_TTL", "")
	t.Setenv("MAX_ACTIVE_GAMES", "0")
	if _, err := loadConfig(); err == nil {
		t.Fatal("zero capacity")
	}
	t.Setenv("MAX_ACTIVE_GAMES", "42")
	if c, err := loadConfig(); err != nil || c.maxGames != 42 {
		t.Fatal(c, err)
	}
}
