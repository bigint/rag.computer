package idempotency

import (
	"bytes"
	"net/http"
	"strings"
)

type capture struct {
	http.ResponseWriter
	status   int
	body     bytes.Buffer
	overflow bool
}

type outcome struct {
	status      int
	body        []byte
	contentType string
	replayable  bool
}

func (c *capture) WriteHeader(status int) {
	if c.status == 0 && status >= 200 {
		c.status = status
	}
	c.ResponseWriter.WriteHeader(status)
}

func (c *capture) Write(data []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	if !c.overflow {
		if c.body.Len()+len(data) > maxBody {
			c.overflow = true
			c.body = bytes.Buffer{}
		} else {
			c.body.Write(data)
		}
	}
	return c.ResponseWriter.Write(data)
}

func (c *capture) Flush() {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	_ = http.NewResponseController(c.ResponseWriter).Flush()
}

func (c *capture) Unwrap() http.ResponseWriter {
	return c.ResponseWriter
}

func (c *capture) result(finished bool) outcome {
	status := c.status
	if status == 0 {
		status = http.StatusOK
		if !finished {
			status = http.StatusInternalServerError
		}
	}
	body := c.body.Bytes()
	if body == nil {
		body = []byte{}
	}
	contentType := c.Header().Get("Content-Type")
	return outcome{
		status:      status,
		body:        body,
		contentType: contentType,
		replayable:  finished && !c.overflow && !strings.HasPrefix(contentType, "text/event-stream"),
	}
}

func (o outcome) succeeded() bool {
	return o.status >= 200 && o.status < 300
}
