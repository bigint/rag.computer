package main

import (
	"context"
	"errors"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/store"
)

var errNoUser = errors.New("no user has that email address")

func setPassword(ctx context.Context, st *store.Store, email string, password string) error {
	_, err := auth.ResetPassword(ctx, st, email, password)
	if errors.Is(err, auth.ErrNoUser) {
		return errNoUser
	}
	return err
}
