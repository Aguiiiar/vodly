package main

import (
	"context"
	"errors"
	"github.com/Aguiiiar/vodly/internal/database"
	"github.com/Aguiiiar/vodly/internal/server"
	"github.com/Aguiiiar/vodly/internal/workers"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	if e := run(); e != nil {
		slog.Error("Vodly não pôde iniciar", "error", e)
		os.Exit(1)
	}
}
func run() error {
	// Project-local media tools take priority without changing the user's global PATH.
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	paths := []string{}
	for _, relative := range []string{".tools/ffmpeg", ".tools/media/bin"} {
		p := filepath.Join(wd, relative)
		if st, e := os.Stat(p); e == nil && st.IsDir() {
			paths = append(paths, p)
		}
	}
	paths = append(paths, os.Getenv("PATH"))
	if err = os.Setenv("PATH", strings.Join(paths, string(os.PathListSeparator))); err != nil {
		return err
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	dir := os.Getenv("VODLY_DATA")
	if dir == "" {
		dir = "data"
	}
	dir, e := filepath.Abs(dir)
	if e != nil {
		return e
	}
	if e = server.Prepare(dir); e != nil {
		return e
	}
	// A single process owns the job queue and restart recovery for this data directory.
	lock, e := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return errors.New("esta pasta de dados já está em uso por outra instância")
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	db, e := database.Open(dir)
	if e != nil {
		return e
	}
	defer db.Close()
	if e = db.Recover(); e != nil {
		return e
	}
	addr := os.Getenv("VODLY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8787"
	}
	host, _, e := net.SplitHostPort(addr)
	if e != nil {
		return e
	}
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return errors.New("VODLY_ADDR precisa usar um endereço de loopback")
	}
	listener, e := net.Listen("tcp", addr)
	if e != nil {
		return e
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	worker := &workers.Worker{Store: db, Dir: dir}
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	app := &server.Server{DB: db, Worker: worker, Dir: dir}
	httpServer := &http.Server{Handler: app.Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	errs := make(chan error, 1)
	go func() { errs <- httpServer.Serve(listener) }()
	slog.Info("Vodly pronto", "url", "http://"+addr)
	select {
	case <-ctx.Done():
	case e = <-errs:
		if !errors.Is(e, http.ErrServerClosed) {
			stop()
			<-done
			return e
		}
	}
	stop()
	e = server.Shutdown(context.Background(), httpServer)
	<-done
	return e
}
