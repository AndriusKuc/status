// Command kafana serves a Balkan dish for every HTTP status code.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/AndriusKuc/status/assets"
	"github.com/AndriusKuc/status/internal/export"
	"github.com/AndriusKuc/status/internal/server"
	"github.com/AndriusKuc/status/internal/site"
)

const usage = `Usage:
  kafana serve   [-addr :8080] [-base-url URL]   run the web service
  kafana export  [-out dist]   [-base-url URL]   write the site as static files
  kafana credits                                 print photo credits as Markdown

Environment:
  PORT      port to listen on when -addr is not given
  BASE_URL  public address of the site, used when -base-url is not given
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "kafana:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	command := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command, args = args[0], args[1:]
	}

	switch command {
	case "serve":
		return serve(ctx, args, stderr)
	case "export":
		return exportSite(args, stderr)
	case "credits":
		return credits(stdout)
	case "help":
		fmt.Fprint(stdout, usage)
		return nil
	default:
		fmt.Fprint(stderr, usage)
		return fmt.Errorf("unknown command %q", command)
	}
}

func serve(ctx context.Context, args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", defaultAddr(), "address to listen on")
	baseURL := flags.String("base-url", os.Getenv("BASE_URL"), "public address of the site")
	if err := flags.Parse(args); err != nil {
		return err
	}

	s, err := site.New(assets.FS())
	if err != nil {
		return err
	}

	log := slog.New(slog.NewTextHandler(stderr, nil))
	srv := &http.Server{
		Addr:              *addr,
		Handler:           server.New(s, server.Options{BaseURL: *baseURL, Logger: log}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	failed := make(chan error, 1)
	go func() {
		log.Info("kafana is open", "addr", *addr, "dishes", s.Menu().Len())
		failed <- srv.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	log.Info("kafana is closing")
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func exportSite(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "dist", "directory to write the static site to")
	baseURL := flags.String("base-url", os.Getenv("BASE_URL"), "public address of the site")
	if err := flags.Parse(args); err != nil {
		return err
	}

	s, err := site.New(assets.FS())
	if err != nil {
		return err
	}
	if err := export.Write(s, *out, *baseURL); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "wrote %d dishes to %s\n", s.Menu().Len(), *out)
	return nil
}

func defaultAddr() string {
	if port := os.Getenv("PORT"); port != "" {
		return net.JoinHostPort("", port)
	}
	return ":8080"
}
