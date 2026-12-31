package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mami0tsu/dotfiles/agents/mcp/internal/api"
	"github.com/mami0tsu/dotfiles/agents/mcp/internal/tasks"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("MCP server failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	home, inbox := os.Getenv("HOME_HASH"), os.Getenv("INBOX_HASH")
	for _, h := range []string{home, inbox} {
		if b, err := hex.DecodeString(h); err != nil || len(b) != 32 || home == inbox {
			return errors.New("need distinct HOME_HASH and INBOX_HASH (SHA-256)")
		}
	}
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "/data/db/tasks.sqlite"
	}
	s, err := tasks.Open(path)
	if err != nil {
		return fmt.Errorf("open task store: %w", err)
	}
	defer s.Close()
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8787"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := http.Server{
		Handler:           api.New(s, home, inbox),
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      55 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	slog.Info("MCP server listening", "addr", listener.Addr().String())
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
