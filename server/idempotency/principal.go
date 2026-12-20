package idempotency

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
)

func principalKey(r *http.Request, trustedProxies []string) string {
	if token, ok := auth.BearerToken(r); ok && strings.HasPrefix(token, auth.APIKeyPrefix) {
		return "key:" + hex.EncodeToString(auth.Digest(token))
	}
	if token, ok := auth.SessionToken(r); ok {
		return "sess:" + hex.EncodeToString(auth.Digest(token))
	}
	if ip := audit.ResolveClientIP(r, trustedProxies); ip != "" {
		return "ip:" + ip
	}
	var random [16]byte
	_, _ = rand.Read(random[:])
	return "anon:" + hex.EncodeToString(random[:])
}

func keyHash(given string, method string, path string) string {
	sum := sha256.Sum256([]byte(given + "|" + method + "|" + path))
	return hex.EncodeToString(sum[:])
}

func bodyDigest(body []byte) []byte {
	sum := sha256.Sum256(body)
	return sum[:]
}
