package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

const (
	signInFailures = 10
	signInWindow   = 15 * time.Minute
)

var signInThrottle = auth.NewThrottle(signInFailures, signInWindow)

var (
	errWrongSignIn    = httpapi.ErrMessage(http.StatusUnauthorized, "That email or password is wrong.")
	errWrongSetupCode = httpapi.ErrMessage(http.StatusForbidden, "That setup code is wrong.")
	errSetUpAlready   = httpapi.ErrMessage(http.StatusConflict, "bigRAG is already set up.")
	errNoUser         = httpapi.ErrNotFound("user")
)

func (s *AppState) authRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/auth/setup-status", Handler: s.handleSetupStatus},
		{Pattern: "POST /v1/auth/setup", Handler: s.handleSetup},
		{Pattern: "POST /v1/auth/login", Handler: s.handleLogin},
		{Pattern: "POST /v1/auth/logout", Handler: s.handleLogout},
		{Pattern: "POST /v1/auth/logout-all", Handler: s.handleLogoutAll},
		{Pattern: "GET /v1/auth/me", Handler: s.handleMe},
		{Pattern: "GET /v1/auth/whoami", Handler: s.handleWhoami},
		{Pattern: "POST /v1/auth/password", Handler: s.handlePassword},
	}
}

func authFailure(err error) error {
	if errors.Is(err, auth.ErrPasswordBusy) {
		return httpapi.ErrBusy
	}
	return err
}

func throttled(key string) error {
	wait := signInThrottle.Wait(key)
	if wait <= 0 {
		return nil
	}
	return &httpapi.Error{
		Status:     http.StatusTooManyRequests,
		Code:       "too_many_attempts",
		Message:    "Too many failed tries; wait a few minutes and try again.",
		RetryAfter: wait.Round(time.Second),
	}
}

func (s *AppState) cookies(ctx context.Context) auth.CookiePolicy {
	return auth.CookiePolicyFor(ctx, s.Core.Config, s.Core.Settings)
}

func writeWithCookie(w http.ResponseWriter, status int, cookie string, body any) error {
	w.Header().Set("Set-Cookie", cookie)
	w.Header().Set("Cache-Control", "no-store")
	return httpapi.WriteJSON(w, status, body)
}

func (s *AppState) handleSetupStatus(w http.ResponseWriter, r *http.Request) error {
	hasUser, err := auth.HasUser(r.Context(), s.Core.Store.Read())
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.SetupStatus{NeedsSetup: !hasUser, Version: s.Core.Config.Version})
}

func (s *AppState) handleSetup(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	input, err := httpapi.ReadJSON[model.SetupInput](r)
	if err != nil {
		return err
	}
	key := auth.ThrottleKey("setup", audit.ClientIP(r))
	if err := throttled(key); err != nil {
		return err
	}
	hasUser, err := auth.HasUser(ctx, s.Core.Store.Read())
	if err != nil {
		return err
	}
	if hasUser {
		return errSetUpAlready
	}
	if !auth.SetupCodeMatches(s.Core.Config.SecretKey, input.SetupCode) {
		signInThrottle.Fail(key)
		return errWrongSetupCode
	}
	var invalid form.FieldErrors
	email, displayName := auth.CheckAccount(&invalid, input.Email, input.Password, input.DisplayName)
	if err := invalid.Err(); err != nil {
		return err
	}
	hash, err := auth.HashPassword(ctx, input.Password)
	if err != nil {
		return authFailure(err)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	user, err := auth.CreateFirstAdmin(ctx, tx, email, displayName, hash)
	if errors.Is(err, auth.ErrSetupClosed) {
		return errSetUpAlready
	}
	if err != nil {
		return err
	}
	session, err := auth.StartSession(ctx, tx, user.ID)
	if err != nil {
		return err
	}
	actor := audit.ActorFrom(r).As(&user.ID, user.Email)
	err = audit.Record(ctx, tx, actor, "auth.setup", "user", user.ID.String(),
		map[string]any{"email": user.Email, "role": string(user.Role)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	signInThrottle.Clear(key)
	return writeWithCookie(w, http.StatusCreated, s.cookies(ctx).SessionCookie(session), model.Me{User: user})
}

func (s *AppState) handleLogin(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	input, err := httpapi.ReadJSON[model.LoginInput](r)
	if err != nil {
		return err
	}
	email := auth.NormalizeEmail(input.Email)
	var invalid form.FieldErrors
	if email == "" {
		invalid.Add("email", "can't be blank")
	}
	if input.Password == "" {
		invalid.Add("password", "can't be blank")
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	key := auth.ThrottleKey("login", audit.ClientIP(r), email)
	if err := throttled(key); err != nil {
		return err
	}
	verified, err := auth.Authenticate(ctx, s.Core.Store.Read(), email, input.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		signInThrottle.Fail(key)
		actor := audit.ActorFrom(r).As(nil, email)
		err := audit.RecordAlone(ctx, s.Core.Store, actor, "auth.login_failed", "user", "",
			map[string]any{"email": email})
		if err != nil {
			return err
		}
		return errWrongSignIn
	}
	if err != nil {
		return authFailure(err)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	user, err := verified.MarkSignedIn(ctx, tx)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		return errWrongSignIn
	}
	if err != nil {
		return err
	}
	session, err := auth.StartSession(ctx, tx, user.ID)
	if err != nil {
		return err
	}
	actor := audit.ActorFrom(r).As(&user.ID, user.Email)
	if err := audit.Record(ctx, tx, actor, "auth.login", "user", user.ID.String(), nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	signInThrottle.Clear(key)
	return writeWithCookie(w, http.StatusOK, s.cookies(ctx).SessionCookie(session), model.Me{User: user})
}

func (s *AppState) handleLogout(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := signedIn(r)
	if err != nil {
		return err
	}
	if p.SessionID != nil {
		tx, err := s.Core.Store.Write(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())
		if err := auth.EndSession(ctx, tx, *p.SessionID); err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.ActorFrom(r), "auth.logout", "user", userResourceID(p), nil); err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return writeWithCookie(w, http.StatusOK, s.cookies(ctx).ClearedCookie(),
		model.Status{Status: "ok", Message: "Signed out."})
}

func (s *AppState) handleLogoutAll(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := sessionOnly(r)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := auth.EndUserSessions(ctx, tx, *p.UserID); err != nil {
		return err
	}
	if err := audit.Record(ctx, tx, audit.ActorFrom(r), "auth.logout_all", "user", userResourceID(p), nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return writeWithCookie(w, http.StatusOK, s.cookies(ctx).ClearedCookie(),
		model.Status{Status: "ok", Message: "Signed out everywhere."})
}

func (s *AppState) handleMe(w http.ResponseWriter, r *http.Request) error {
	p, err := signedIn(r)
	if err != nil {
		return err
	}
	if p.UserID == nil {
		return errNoUser
	}
	user, err := auth.FindUser(r.Context(), s.Core.Store.Read(), *p.UserID)
	if err != nil {
		return err
	}
	if user == nil {
		return errNoUser
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.Me{User: *user})
}

func (s *AppState) handleWhoami(w http.ResponseWriter, r *http.Request) error {
	p, err := signedIn(r)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, whoami(p))
}

func whoami(p *auth.Principal) model.Whoami {
	out := model.Whoami{
		Authenticated: true,
		AuthMethod:    p.Method,
		UserID:        p.UserID,
		UserEmail:     p.Email,
		DisplayName:   p.DisplayName,
		Role:          p.Role,
		APIKeyID:      p.APIKeyID,
		MCP:           p.MCP,
	}
	if p.Method == auth.MethodAPIKey {
		out.APIKeyName = &p.APIKeyName
		if p.Scopes != nil {
			out.Scopes = &p.Scopes
		}
	}
	if p.Collection != "" {
		out.Collection = &p.Collection
	}
	if p.Tenant != "" {
		out.Tenant = &p.Tenant
	}
	return out
}

func (s *AppState) handlePassword(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := sessionOnly(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.PasswordInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	if input.CurrentPassword == "" {
		invalid.Add("current_password", "can't be blank")
	}
	if problem := auth.PasswordProblem(input.NewPassword); problem != "" {
		invalid.Add("new_password", problem)
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	err = auth.CheckCurrentPassword(ctx, s.Core.Store.Read(), *p.UserID, input.CurrentPassword)
	switch {
	case errors.Is(err, auth.ErrWrongPassword):
		return form.Invalid("current_password", "is wrong")
	case errors.Is(err, auth.ErrNoUser):
		return errNoUser
	case err != nil:
		return authFailure(err)
	}
	hash, err := auth.HashPassword(ctx, input.NewPassword)
	if err != nil {
		return authFailure(err)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	err = auth.SetPassword(ctx, tx, *p.UserID, hash)
	if errors.Is(err, auth.ErrNoUser) {
		return errNoUser
	}
	if err != nil {
		return err
	}
	if err := audit.Record(ctx, tx, audit.ActorFrom(r), "user.password_change", "user", userResourceID(p), nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return writeWithCookie(w, http.StatusOK, s.cookies(ctx).ClearedCookie(),
		model.Status{Status: "ok", Message: "Password changed; sign in again."})
}

func userResourceID(p *auth.Principal) string {
	if p.UserID == nil {
		return ""
	}
	return p.UserID.String()
}
