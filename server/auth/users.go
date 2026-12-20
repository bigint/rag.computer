package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const MaxDisplayName = 120

const setupLock = 734119001

const UserColumns = "id, email, display_name, role, last_login_at, created_at, updated_at"

var emailPattern = regexp.MustCompile(
	`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9](?:[A-Za-z0-9\-]*[A-Za-z0-9])?(?:\.[A-Za-z0-9](?:[A-Za-z0-9\-]*[A-Za-z0-9])?)+$`)

func ScanUser(row pgx.Row) (model.User, error) {
	var user model.User
	err := row.Scan(&user.ID, &user.Email, &user.DisplayName, &user.Role,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	return user, err
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func EmailProblem(email string) string {
	if email == "" {
		return "can't be blank"
	}
	local, domain, _ := strings.Cut(email, "@")
	if len(email) > 254 || len(local) > 64 || len(domain) > 253 || !emailPattern.MatchString(email) {
		return "isn't a valid email address"
	}
	return ""
}

func DisplayNameProblem(name string) string {
	if utf8.RuneCountInString(name) > MaxDisplayName {
		return "is too long (maximum is 120 characters)"
	}
	return ""
}

func CheckAccount(invalid *form.FieldErrors, email string, password string, displayName string) (string, string) {
	email = NormalizeEmail(email)
	if problem := EmailProblem(email); problem != "" {
		invalid.Add("email", problem)
	}
	if problem := PasswordProblem(password); problem != "" {
		invalid.Add("password", problem)
	}
	displayName = strings.TrimSpace(displayName)
	if problem := DisplayNameProblem(displayName); problem != "" {
		invalid.Add("display_name", problem)
	}
	return email, displayName
}

func HasUser(ctx context.Context, db store.DB) (bool, error) {
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM users)").Scan(&exists); err != nil {
		return false, storeError("count users", err)
	}
	return exists, nil
}

func FindUser(ctx context.Context, db store.DB, id uuid.UUID) (*model.User, error) {
	user, err := ScanUser(db.QueryRow(ctx, "SELECT "+UserColumns+" FROM users WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, storeError("find user", err)
	}
	return &user, nil
}

type Verified struct {
	User    model.User
	newHash string
}

func Authenticate(ctx context.Context, db store.DB, email string, password string) (Verified, error) {
	email = NormalizeEmail(email)
	if email == "" || password == "" || utf8.RuneCountInString(password) > MaxPasswordLength {
		return Verified{}, ErrInvalidCredentials
	}
	var user model.User
	var passwordHash string
	err := db.QueryRow(ctx,
		"SELECT "+UserColumns+", password_hash FROM users WHERE email = $1", email,
	).Scan(&user.ID, &user.Email, &user.DisplayName, &user.Role,
		&user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt, &passwordHash)
	found := true
	if errors.Is(err, pgx.ErrNoRows) {
		found = false
	} else if err != nil {
		return Verified{}, storeError("find user", err)
	}
	var hash *string
	if found {
		hash = &passwordHash
	}
	matches, err := VerifyPassword(password, hash)
	if err != nil {
		return Verified{}, passwordError(err)
	}
	if !found || !matches {
		return Verified{}, ErrInvalidCredentials
	}
	verified := Verified{User: user}
	if NeedsRehash(passwordHash) {
		newHash, err := HashPassword(ctx, password)
		if err != nil {
			return Verified{}, passwordError(err)
		}
		verified.newHash = newHash
	}
	return verified, nil
}

func (v Verified) MarkSignedIn(ctx context.Context, db store.DB) (model.User, error) {
	now := store.Now()
	user, err := ScanUser(db.QueryRow(ctx,
		`UPDATE users SET last_login_at = $1,
                password_hash = COALESCE(NULLIF($2, ''), password_hash)
         WHERE id = $3 RETURNING `+UserColumns,
		now, v.newHash, v.User.ID))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return model.User{}, storeError("mark signed in", err)
	}
	return user, nil
}

func CreateFirstAdmin(ctx context.Context, tx store.Tx, email string, displayName string, passwordHash string) (model.User, error) {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(setupLock)); err != nil {
		return model.User{}, storeError("lock setup", err)
	}
	exists, err := HasUser(ctx, tx)
	if err != nil {
		return model.User{}, err
	}
	if exists {
		return model.User{}, ErrSetupClosed
	}
	now := store.Now()
	user, err := ScanUser(tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name, role, last_login_at, created_at, updated_at)
         VALUES ($1, $2, $3, 'admin', $4, $4, $4) RETURNING `+UserColumns,
		email, passwordHash, displayName, now))
	if err != nil {
		return model.User{}, storeError("create user", err)
	}
	return user, nil
}

func CheckCurrentPassword(ctx context.Context, db store.DB, userID uuid.UUID, current string) error {
	var hash string
	err := db.QueryRow(ctx, "SELECT password_hash FROM users WHERE id = $1", userID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNoUser
	}
	if err != nil {
		return storeError("find user", err)
	}
	if current == "" || utf8.RuneCountInString(current) > MaxPasswordLength {
		return ErrWrongPassword
	}
	matches, err := VerifyPassword(current, &hash)
	if err != nil {
		return passwordError(err)
	}
	if !matches {
		return ErrWrongPassword
	}
	return nil
}

func SetPassword(ctx context.Context, db store.DB, userID uuid.UUID, passwordHash string) error {
	done, err := db.Exec(ctx, "UPDATE users SET password_hash = $1, updated_at = $2 WHERE id = $3",
		passwordHash, store.Now(), userID)
	if err != nil {
		return storeError("set password", err)
	}
	if done.RowsAffected() == 0 {
		return ErrNoUser
	}
	if _, err := db.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID); err != nil {
		return storeError("end sessions", err)
	}
	return nil
}

func ResetPassword(ctx context.Context, st *store.Store, email string, password string) (model.User, error) {
	if problem := PasswordProblem(password); problem != "" {
		return model.User{}, form.Invalid("password", problem)
	}
	hash, err := HashPassword(ctx, password)
	if err != nil {
		return model.User{}, passwordError(err)
	}
	tx, err := st.Write(ctx)
	if err != nil {
		return model.User{}, storeError("reset password", err)
	}
	defer tx.Rollback(context.Background())
	user, err := ScanUser(tx.QueryRow(ctx, "SELECT "+UserColumns+" FROM users WHERE email = $1 FOR UPDATE",
		NormalizeEmail(email)))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNoUser
	}
	if err != nil {
		return model.User{}, storeError("reset password", err)
	}
	if err := SetPassword(ctx, tx, user.ID, hash); err != nil {
		return model.User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.User{}, storeError("reset password", err)
	}
	return user, nil
}
