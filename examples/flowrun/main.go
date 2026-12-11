// Command flowrun is a flow editor whose flows run on the server: Flowit's editor (package flowit of
// tabler-templ) in blueprint mode, and Flowit's Go engine (github.com/mind-vm/flowit/go/engine) behind its SSE
// transport. The engine belongs to this app, not to tabler-templ; see README.md.
//
//	cd examples/flowrun && go run .            # http://127.0.0.1:8392
//	go run . -slow 2s                          # the slow node takes longer: time to press Stop or Step
//	go run . -addr 0.0.0.0:8392                # reachable from other machines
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
		fmt.Fprintln(os.Stderr, "flowrun:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("flowrun", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8392", "address to listen on")
	slow := fs.Duration("slow", 800*time.Millisecond, "how long the node \"Wait\" takes")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	app := New(Options{Slow: *slow})
	srv := &http.Server{Addr: *addr, Handler: app.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	slog.Info("flowrun is running", "addr", "http://"+*addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
