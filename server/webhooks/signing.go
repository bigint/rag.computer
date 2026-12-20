package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"
)

const userAgent = "bigrag-webhooks/1.0"

func Sign(secret, timestamp string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func signedHeaders(header http.Header, payload []byte, secret, event, delivery string, at time.Time) {
	timestamp := strconv.FormatInt(at.Unix(), 10)
	header.Set("Content-Type", "application/json")
	header.Set("X-BigRAG-Signature", Sign(secret, timestamp, payload))
	header.Set("X-BigRAG-Timestamp", timestamp)
	header.Set("X-BigRAG-Event", event)
	header.Set("X-BigRAG-Delivery", delivery)
	header.Set("User-Agent", userAgent)
}
