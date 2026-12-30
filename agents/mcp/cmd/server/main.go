package main

import (
	"context"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mami0tsu/dotfiles/agents/mcp/internal/api"
	"github.com/mami0tsu/dotfiles/agents/mcp/internal/tasks"
)

func main() {
	home, inbox := os.Getenv("HOME_HASH"), os.Getenv("INBOX_HASH")
	for _, h := range []string{home, inbox} {
		if b, err := hex.DecodeString(h); err != nil || len(b) != 32 || home == inbox {
			log.Fatal("need distinct HOME_HASH and INBOX_HASH (SHA-256)")
		}
	}
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "/data/db/tasks.sqlite"
	}
	s, err := tasks.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	addr := os.Getenv("LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8787"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := http.Server{Addr: addr, Handler: api.New(s, home, inbox), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 55 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		server.Close()
	}()
	log.Print("listening on ", addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
