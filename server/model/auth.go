package model

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type AuthMethod string

const (
	AuthMethodSession AuthMethod = "session"
	AuthMethodAPIKey  AuthMethod = "api_key"
)

type User struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	Role        Role       `json:"role"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Me struct {
	User User `json:"user"`
}

type SetupStatus struct {
	NeedsSetup bool   `json:"needs_setup"`
	Version    string `json:"version"`
}

type SetupInput struct {
	SetupCode   string `json:"setup_code"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type PasswordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type Whoami struct {
	Authenticated bool       `json:"authenticated"`
	AuthMethod    AuthMethod `json:"auth_method"`
	UserID        *uuid.UUID `json:"user_id"`
	UserEmail     string     `json:"user_email"`
	DisplayName   string     `json:"display_name"`
	Role          Role       `json:"role"`
	APIKeyID      *uuid.UUID `json:"api_key_id"`
	APIKeyName    *string    `json:"api_key_name"`
	Scopes        *[]string  `json:"scopes"`
	Collection    *string    `json:"collection"`
	Tenant        *string    `json:"tenant"`
	MCP           bool       `json:"mcp"`
}

func authDeclarations() []declaration {
	return []declaration{
		enumOf(RoleAdmin, RoleMember),
		enumOf(AuthMethodSession, AuthMethodAPIKey),
		typeOf(User{}),
		typeOf(Me{}),
		typeOf(SetupStatus{}),
		typeOf(SetupInput{}),
		typeOf(LoginInput{}),
		typeOf(PasswordInput{}),
		typeOf(Whoami{}),
	}
}
