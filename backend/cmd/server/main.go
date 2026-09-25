// Command server exposes a read-only JSON API over the local Claude Code
// configuration (~/.claude), for the claude-visualisator dashboard.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"claude-visualisator/internal/api"
	"claude-visualisator/internal/paths"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7777", "listen address")
	claudeDir := flag.String("claude-dir", "", "override ~/.claude location")
	claudeJSON := flag.String("claude-json", "", "override ~/.claude.json location")
	projectDir := flag.String("project-dir", "", "override the current project directory")
	flag.Parse()

	layout := paths.Resolve(*claudeDir, *claudeJSON, *projectDir)
	log.Printf("claude dir: %s", layout.ClaudeDir)
	log.Printf("claude json: %s", layout.ClaudeJSON)
	log.Printf("project dir: %s", layout.ProjectDir)

	srv := &api.Server{Layout: layout}
	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("listening on http://%s", *addr)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
