// Command server runs the pack calculator HTTP service:
// serves /api/v1/* JSON endpoints and the embedded React UI
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/domain/packs"
	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/infrastructure/memory"
	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/transport/httpapi"
)

const (
	defaultPackSizes = "250,500,1000,2000,5000"
	defaultPort      = "8080"
	shutdownTimeout  = 10 * time.Second
)

//go:embed all:web/dist
var embeddedWeb embed.FS

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	initial, err := parsePackSizes(getEnv("PACK_SIZES", defaultPackSizes))
	if err != nil {
		slog.Error("invalid PACK_SIZES", "error", err)
		os.Exit(1)
	}

	repo, err := memory.NewPackSizeRepository(initial)
	if err != nil {
		slog.Error("repository init: %v", "error", err)
		os.Exit(1)
	}

	router := httpapi.NewRouter(httpapi.NewHandler(repo), webDistFS())
	addr := ":" + getEnv("PORT", defaultPort)
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}

	slog.Info("shutdown complete")
}

func webDistFS() fs.FS {
	sub, err := fs.Sub(embeddedWeb, "web/dist")
	if err != nil {
		log.Printf("embedded web disabled: %v", err)
		return nil
	}

	entries, err := fs.ReadDir(sub, ".")
	if err != nil || len(entries) == 0 {
		log.Println("embedded web disabled: web/dist is empty")
		return nil
	}
	return sub
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func parsePackSizes(raw string) ([]packs.PackSize, error) {
	fields := strings.Split(raw, ",")
	sizes := make([]packs.PackSize, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("pack size %q is not a number: %w", f, err)
		}
		s, err := packs.NewPackSize(n)
		if err != nil {
			return nil, err
		}
		sizes = append(sizes, s)
	}
	return sizes, nil
}
