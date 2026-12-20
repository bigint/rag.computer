package listen

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const headerReadTimeout = 10 * time.Second

const acceptBackoff = 100 * time.Millisecond

func Serve(ctx context.Context, listener net.Listener, handler http.Handler, grace time.Duration) {
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: headerReadTimeout,
		IdleTimeout:       headerReadTimeout,
		Protocols:         &protocols,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = server.Serve(retryAccept{listener})
	}()

	<-ctx.Done()
	drain, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		_ = server.Close()
		slog.Warn("requests were still running; cut them off")
	}
	<-served
}

type retryAccept struct {
	net.Listener
}

func (l retryAccept) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err == nil {
			return conn, nil
		}
		if errors.Is(err, net.ErrClosed) {
			return nil, err
		}
		slog.Warn("accept failed", "error", err.Error())
		time.Sleep(acceptBackoff)
	}
}
