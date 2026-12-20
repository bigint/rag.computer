package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"unicode/utf8"
)

const nonceSize = 12

var (
	errTooShort    = errors.New("vault: sealed value too short")
	errDoesNotOpen = errors.New("vault: value does not open")
)

type Vault struct {
	cipher cipher.AEAD
}

func New(key [32]byte) *Vault {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return &Vault{cipher: gcm}
}

func (v *Vault) String() string {
	return "Vault"
}

func (v *Vault) Seal(binding Binding, value []byte) []byte {
	nonce := make([]byte, nonceSize, nonceSize+len(value)+v.cipher.Overhead())
	_, _ = rand.Read(nonce)
	return v.cipher.Seal(nonce, nonce, value, []byte(binding.String()))
}

func (v *Vault) Open(binding Binding, sealed []byte) ([]byte, error) {
	if len(sealed) < nonceSize {
		return nil, errTooShort
	}
	nonce := sealed[:nonceSize]
	ciphertext := sealed[nonceSize:]
	value, err := v.cipher.Open(nil, nonce, ciphertext, []byte(binding.String()))
	if err != nil {
		return nil, errDoesNotOpen
	}
	return value, nil
}

func (v *Vault) SealString(binding Binding, value string) []byte {
	return v.Seal(binding, []byte(value))
}

func (v *Vault) OpenString(binding Binding, sealed []byte) (string, error) {
	value, err := v.Open(binding, sealed)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(value) {
		return "", errDoesNotOpen
	}
	return string(value), nil
}

func (v *Vault) SealOptional(binding Binding, value string) []byte {
	if value == "" {
		return nil
	}
	return v.SealString(binding, value)
}

func (v *Vault) OpenOptional(binding Binding, sealed []byte) (string, error) {
	if len(sealed) == 0 {
		return "", nil
	}
	return v.OpenString(binding, sealed)
}
