package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"memdroid/internal/app"
	"memdroid/internal/cli"
	"memdroid/internal/driver/adb"
	"memdroid/internal/server"
)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "memdroid:", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address for the Web UI/API")
	token := flag.String("token", os.Getenv("MEMDROID_TOKEN"), "require this auth token on /api and /ws (empty = no auth)")
	fileRoot := flag.String("file-root", ".", "confine API file reads/writes to this directory (empty = unrestricted)")
	flag.Parse()

	d := adb.New()
	st := app.NewState(d)
	console := cli.New(st, d, os.Stdin, os.Stdout)
	console.AutoSelectDevice()

	if !server.IsLoopback(*addr) && *token == "" {
		_, _ = fmt.Fprintf(os.Stderr,
			"WARNING: binding %s exposes root memory access to the network with no auth. Use -addr 127.0.0.1:PORT or set -token.\n",
			*addr)
	}

	srv, err := server.New(server.Config{
		Addr:     *addr,
		Token:    *token,
		FileRoot: *fileRoot,
	}, st, d)
	if err != nil {
		return err
	}

	serverURL := server.DisplayURL(*addr)
	fmt.Printf("Web UI: %s\n", serverURL)
	if *token != "" {
		fmt.Printf("Auth token required — open %s/?token=<token>\n", serverURL)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	serverDone := make(chan error, 1)
	go func() { serverDone <- srv.ListenAndServe() }()
	cliDone := make(chan struct{})
	go func() {
		defer close(cliDone)
		console.Run(serverURL)
	}()
	var runErr error
	select {
	case <-ctx.Done():
	case <-cliDone:
	case runErr = <-serverDone:
	}
	closeErr := st.Close()
	return errors.Join(runErr, closeErr, srv.Shutdown())
}
