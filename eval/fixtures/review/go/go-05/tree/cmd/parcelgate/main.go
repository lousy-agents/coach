// Command parcelgate serves shipments over HTTP.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/parcelgate/internal/app"
	"example.com/parcelgate/internal/httpapi"
	"example.com/parcelgate/internal/store"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var opts options
	flags := flag.NewFlagSet("parcelgate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&opts.addr, "addr", "localhost:8080", "address to listen on")
	flags.StringVar(&opts.tokens, "tokens", "", "JSON file that maps bearer tokens to accounts")
	flags.StringVar(&opts.open, "open", "", "JSON file with open shipments to start with")
	flags.StringVar(&opts.archiveDriver, "archive-driver", "", "database/sql driver of the archive")
	flags.StringVar(&opts.archiveDSN, "archive-dsn", "", "data source name of the archive")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if opts.tokens == "" || flags.NArg() > 0 {
		flags.Usage()
		return 2
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := serve(ctx, opts, stdout, slog.New(slog.NewTextHandler(stderr, nil))); err != nil {
		fmt.Fprintf(stderr, "parcelgate: %v\n", err)
		return 1
	}
	return 0
}

type options struct {
	addr, tokens, open        string
	archiveDriver, archiveDSN string
}

// serve runs until ctx ends and then lets the open requests finish.
func serve(ctx context.Context, opts options, stdout io.Writer, log *slog.Logger) (err error) {
	tokens, err := readJSON[map[string]string](opts.tokens)
	if err != nil {
		return err
	}
	shipments, err := loadShipments(opts.open)
	if err != nil {
		return err
	}
	open, err := store.New(shipments...)
	if err != nil {
		return err
	}
	var past *sql.DB
	if opts.archiveDriver != "" {
		if past, err = sql.Open(opts.archiveDriver, opts.archiveDSN); err != nil {
			return fmt.Errorf("open archive: %w", err)
		}
		defer func() { err = errors.Join(err, past.Close()) }()
	}
	listener, err := net.Listen("tcp", opts.addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "listening on http://%s\n", listener.Addr())
	return serveOn(ctx, listener, httpapi.New(app.New(open, past), tokens, log))
}

func serveOn(ctx context.Context, listener net.Listener, handler http.Handler) error {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	grace, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return server.Shutdown(grace)
}
