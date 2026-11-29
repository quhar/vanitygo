package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kucharczyk.im/vanitygo"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("vanitygo", flag.ContinueOnError)
	confFile := fs.String("config", "/etc/vanitygo/config.json", "path to JSON config file")
	listen := fs.String("listen", ":8090", "address to listen on")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cnf, err := vanitygo.LoadConfig(*confFile)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	rd, err := vanitygo.New(cnf)
	if err != nil {
		return fmt.Errorf("create redirector: %w", err)
	}

	srv := &http.Server{
		Addr:              *listen,
		Handler:           rd,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("starting server", "addr", *listen, "config", *confFile)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		return <-errCh
	}
}
