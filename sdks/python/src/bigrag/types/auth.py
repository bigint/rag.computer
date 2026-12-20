from __future__ import annotations

from typing import Any, Literal, TypedDict

Role = Literal["admin", "member"]
AuthMethod = Literal["session", "api_key"]


class SetupStatusResponse(TypedDict):
    needs_setup: bool
    version: str


class LoginBody(TypedDict):
    email: str
    password: str


class SetupBody(TypedDict):
    setup_code: str
    email: str
    password: str
    display_name: str


class ChangePasswordBody(TypedDict):
    current_password: str
    new_password: str


class User(TypedDict):
    id: str
    email: str
    display_name: str
    role: Role
    last_login_at: str | None
    created_at: str
    updated_at: str


class SessionResponse(TypedDict):
    user: User


class WhoamiResponse(TypedDict):
    authenticated: bool
    auth_method: AuthMethod
    user_id: str | None
    user_email: str
    display_name: str
    role: Role
    api_key_id: str | None
    api_key_name: str | None
    scopes: list[str] | None
    collection: str | None
    tenant: str | None
    mcp: bool


class PreferencesResponse(TypedDict):
    data: dict[str, Any]
