package auth

import (
	"errors"
	"fmt"

	"github.com/bigint/rag.computer/server/model"
)

var (
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrSetupClosed        = errors.New("auth: setup is already done")
	ErrNoUser             = errors.New("auth: there is no user with that email address")
	ErrWrongPassword      = errors.New("auth: the current password is wrong")
)

type Role = model.Role

const (
	RoleAdmin  = model.RoleAdmin
	RoleMember = model.RoleMember
)

type Method = model.AuthMethod

const (
	MethodSession = model.AuthMethodSession
	MethodAPIKey  = model.AuthMethodAPIKey
)

func storeError(what string, err error) error {
	return fmt.Errorf("auth: %s: %w", what, err)
}

func passwordError(err error) error {
	return fmt.Errorf("auth: %w", err)
}
