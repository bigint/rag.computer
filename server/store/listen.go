package store

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const relistenEvery = time.Second

type Listener struct {
	store   *Store
	channel string
	conn    *pgx.Conn
}

func (s *Store) Listener(ctx context.Context, channel string) (*Listener, error) {
	listener := &Listener{store: s, channel: channel}
	if err := listener.connect(ctx); err != nil {
		return nil, err
	}
	return listener, nil
}

func (l *Listener) connect(ctx context.Context) error {
	conn, err := pgx.ConnectConfig(ctx, l.store.read.Config().ConnConfig.Copy())
	if err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{l.channel}.Sanitize()); err != nil {
		_ = conn.Close(context.Background())
		return err
	}
	l.conn = conn
	return nil
}

func (l *Listener) Receive(ctx context.Context) (*pgconn.Notification, error) {
	if l.conn == nil {
		if err := l.connect(ctx); err != nil {
			return nil, err
		}
	}
	notification, err := l.conn.WaitForNotification(ctx)
	if err == nil {
		return notification, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	_ = l.conn.Close(context.Background())
	l.conn = nil
	return nil, nil
}

func (l *Listener) Close() {
	if l.conn != nil {
		_ = l.conn.Close(context.Background())
		l.conn = nil
	}
}

func (s *Store) Listen(ctx context.Context, channel string) (<-chan struct{}, error) {
	listener, err := s.Listener(ctx, channel)
	if err != nil {
		return nil, err
	}
	signals := make(chan struct{}, 1)
	signal := func() {
		select {
		case signals <- struct{}{}:
		default:
		}
	}
	go func() {
		defer close(signals)
		defer listener.Close()
		said := false
		for {
			_, err := listener.Receive(ctx)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				if !said {
					slog.Warn("store: couldn't listen again", "channel", channel, "error", err.Error())
					said = true
				}
				timer := time.NewTimer(relistenEvery)
				select {
				case <-ctx.Done():
					timer.Stop()
					return
				case <-timer.C:
				}
				continue
			}
			said = false
			signal()
		}
	}()
	return signals, nil
}
