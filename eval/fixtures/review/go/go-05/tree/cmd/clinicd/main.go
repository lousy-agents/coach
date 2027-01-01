// Command clinicd serves the appointment book of a small clinic.
package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/clinicd/internal/practice"
	"example.com/clinicd/internal/records"
	"example.com/clinicd/internal/web"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "address to listen on")
	config := flag.String("config", "clinic.json", "file with doctors and people")
	data := flag.String("data", "appointments.json", "file with the appointments")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, *listen, *config, *data)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "clinicd:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, listen, config, data string) error {
	setup, err := loadConfig(config)
	if err != nil {
		return fmt.Errorf("%s: %w", config, err)
	}
	store, err := records.Open(data)
	if err != nil {
		return err
	}
	clinic := practice.New(store, setup.doctors, setup.zone, time.Now)
	server := &http.Server{
		Handler:           web.Handler(clinic, setup.people),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", listen)
	if err != nil {
		return err
	}
	fmt.Printf("listening on http://%s\n", listener.Addr())
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}
