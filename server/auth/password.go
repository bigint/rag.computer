package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

var running = make(chan struct{}, 4)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 256
)

const (
	argonMemory  = 19 * 1024
	argonTime    = 2
	argonThreads = 1
	argonSalt    = 16
	argonOutput  = 32
	argonVersion = 0x13
)

var ErrPasswordBusy = errors.New("every password check is in use")

var b64 = base64.RawStdEncoding

var currentParams = fmt.Sprintf("m=%d,t=%d,p=%d", argonMemory, argonTime, argonThreads)

func HashPassword(ctx context.Context, password string) (string, error) {
	select {
	case running <- struct{}{}:
	case <-ctx.Done():
		return "", fmt.Errorf("password hashing stopped: %w", ctx.Err())
	}
	defer func() { <-running }()
	return hashNow(password), nil
}

func VerifyPassword(password string, hash *string) (bool, error) {
	select {
	case running <- struct{}{}:
	default:
		return false, ErrPasswordBusy
	}
	defer func() { <-running }()
	if hash != nil {
		return check(password, *hash)
	}
	_, _ = check(password, dummyHash())
	return false, nil
}

func NeedsRehash(phc string) bool {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v="+strconv.Itoa(argonVersion) {
		return true
	}
	if parts[3] != currentParams {
		return true
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil || len(salt) != argonSalt {
		return true
	}
	out, err := b64.DecodeString(parts[5])
	return err != nil || len(out) != argonOutput
}

func PasswordProblem(password string) string {
	if strings.TrimSpace(password) == "" {
		return "can't be blank"
	}
	chars := utf8.RuneCountInString(password)
	if chars < MinPasswordLength {
		return fmt.Sprintf("is too short (minimum is %d characters)", MinPasswordLength)
	}
	if chars > MaxPasswordLength {
		return fmt.Sprintf("is too long (maximum is %d characters)", MaxPasswordLength)
	}
	return ""
}

func hashNow(password string) string {
	salt := make([]byte, argonSalt)
	_, _ = rand.Read(salt)
	out := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonOutput)
	return fmt.Sprintf("$argon2id$v=%d$%s$%s$%s",
		argonVersion, currentParams, b64.EncodeToString(salt), b64.EncodeToString(out))
}

func check(password string, phc string) (bool, error) {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v="+strconv.Itoa(argonVersion) {
		return false, errors.New("check password: password hash string invalid")
	}
	var memory, passes uint32
	var lanes uint8
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &lanes)
	if err != nil || passes == 0 || lanes == 0 {
		return false, errors.New("check password: invalid parameters")
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, errors.New("check password: invalid salt")
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false, errors.New("check password: invalid output")
	}
	got := argon2.IDKey([]byte(password), salt, passes, memory, lanes, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

var dummyHash = sync.OnceValue(func() string {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)
	return hashNow(hex.EncodeToString(secret))
})
