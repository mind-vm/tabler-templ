// Command admin runs Kontor, the back office of an online shop: the example app of tabler-templ that shows
// the blocks working together on a real database (SQLite).
//
//	cd examples/admin && go run .                      # http://127.0.0.1:8390, data/kontor.db with demo data
//	go run . -today 2026-11-15 -reset                  # a fixed "today": stable figures and screenshots
//	go run . -addr 0.0.0.0:8390                        # reachable from other machines
//
// See README.md for the accounts, the layout and where to look for what.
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
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "kontor:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("kontor", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8390", "address to listen on")
	dbPath := fs.String("db", "data/kontor.db", "SQLite file (data/ is not in git)")
	reset := fs.Bool("reset", false, "delete the database first and start from scratch")
	seed := fs.Bool("seed", true, "fill an empty database with the demo data (120 days of orders)")
	today := fs.String("today", "", "the day to treat as today, YYYY-MM-DD (default: the real day); seed and figures follow it")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg := Config{DBPath: *dbPath, Reset: *reset, Seed: *seed}
	if *today != "" {
		d, err := time.Parse(time.DateOnly, *today)
		if err != nil {
			return fmt.Errorf("-today: want YYYY-MM-DD: %w", err)
		}
		cfg.Today = d
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	app, err := New(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.Close()

	srv := &http.Server{Addr: *addr, Handler: app.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	slog.Info("Kontor is running", "addr", "http://"+*addr, "db", *dbPath)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
