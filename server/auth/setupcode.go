package auth

import (
	"crypto/hkdf"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

const setupCodeBytes = 10

const setupCodeInfo = "bigrag first run"

func SetupCode(secretKey string) string {
	code, err := hkdf.Key(sha256.New, []byte(secretKey), nil, setupCodeInfo, setupCodeBytes)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(code)
}

func SetupCodeMatches(secretKey string, given string) bool {
	given = strings.ToLower(strings.TrimSpace(given))
	return subtle.ConstantTimeCompare([]byte(SetupCode(secretKey)), []byte(given)) == 1
}
