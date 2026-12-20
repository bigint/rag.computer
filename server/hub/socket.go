package hub

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/bigint/rag.computer/server/httpapi"
)

const writeTimeout = 10 * time.Second

const flushTimeout = time.Second

func CheckOrigin(w http.ResponseWriter, r *http.Request, allowed string) bool {
	origin, ok := r.Header["Origin"]
	if ok && len(origin) > 0 && !strings.EqualFold(origin[0], allowed) {
		httpapi.ErrNotAllowed.Respond(w)
		return false
	}
	return true
}

func Write(ws *websocket.Conn, message string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	return ws.Write(ctx, websocket.MessageText, []byte(message)) == nil
}

func Ping(ws *websocket.Conn) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
		defer cancel()
		_ = ws.Ping(ctx)
	}()
}

func Flush(ws *websocket.Conn, outbox <-chan string) {
	for {
		select {
		case message := <-outbox:
			ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
			err := ws.Write(ctx, websocket.MessageText, []byte(message))
			cancel()
			if err != nil {
				return
			}
		default:
			return
		}
	}
}

func Accept(w http.ResponseWriter, r *http.Request, limit int64, ponged func()) (*websocket.Conn, error) {
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
		CompressionMode:    websocket.CompressionDisabled,
		OnPongReceived: func(context.Context, []byte) {
			if ponged != nil {
				ponged()
			}
		},
	})
	if err != nil {
		return nil, err
	}
	ws.SetReadLimit(limit)
	return ws, nil
}
