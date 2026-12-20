from __future__ import annotations

from typing import Any, Literal, NotRequired, TypedDict

from bigrag.types.auth import Role, User
from bigrag.types.collections import VectorIndex
from bigrag.types.embeddings import EmbeddingProvider

InstanceSettingKind = Literal[
    "bool",
    "int",
    "float",
    "string",
    "string_list",
    "int_list",
    "select",
    "secret",
]

InstanceSettingGroup = Literal[
    "security",
    "ingestion",
    "queue",
    "search",
    "chat",
    "webhooks",
    "retention",
]


class InstanceSettingSpec(TypedDict):
    key: str
    group: InstanceSettingGroup
    label: str
    description: str
    kind: InstanceSettingKind
    default: Any
    options: list[str]
    min: int | float | None
    max: int | float | None
    secret: bool


class InstanceSetting(TypedDict):
    key: str
    value: Any
    has_value: bool
    source: Literal["default", "database", "bootstrap"]
    updated_at: str | None
    updated_by: str | None


class InstanceSettingsResponse(TypedDict):
    specs: list[InstanceSettingSpec]
    values: dict[str, InstanceSetting]


class UpdateInstanceSettingsBody(TypedDict):
    values: dict[str, Any]


class ResetInstanceSettingsBody(TypedDict):
    keys: list[str]


class TestInstanceSettingsBody(TypedDict, total=False):
    values: dict[str, Any]


class InstanceSettingsTestResponse(TypedDict):
    status: str
    checked: list[str]
    message: str


class VectorStorageHealth(TypedDict):
    status: str
    error: str | None
    version: str | None


class VectorStorageCollection(TypedDict):
    name: str
    documents: int
    chunks: int
    bytes: int
    vector_rows: int
    vector_bytes: int
    vector_index: VectorIndex


class VectorStorageTotals(TypedDict):
    collections: int
    documents: int
    chunks: int
    bytes: int
    vector_rows: int
    vector_bytes: int


class VectorStorageOverviewResponse(TypedDict):
    provider: str
    health: VectorStorageHealth
    collections: list[VectorStorageCollection]
    totals: VectorStorageTotals


class UserListResponse(TypedDict):
    users: list[User]
    total: int | None
    next_cursor: str | None


class CreateUserBody(TypedDict):
    email: str
    password: str
    display_name: NotRequired[str]
    role: NotRequired[Role]


class UpdateUserBody(TypedDict, total=False):
    email: str
    display_name: str
    role: Role
    password: str


class ApiKey(TypedDict):
    id: str
    name: str
    prefix: str
    active: bool
    scopes: list[str]
    collection: str | None
    tenant: str | None
    last_used_at: str | None
    expires_at: str | None
    created_at: str
    updated_at: str


class CreateApiKeyBody(TypedDict):
    name: str
    expires_at: NotRequired[str]
    scopes: NotRequired[list[str]]
    collection: NotRequired[str]
    tenant: NotRequired[str]


class CreateApiKeyResponse(ApiKey):
    key: str


class UpdateApiKeyBody(TypedDict, total=False):
    name: str
    active: bool
    expires_at: str
    scopes: list[str]
    collection: str
    tenant: str


class ApiKeyListResponse(TypedDict):
    keys: list[ApiKey]
    total: int | None
    next_cursor: str | None


class AuditLogEntry(TypedDict):
    id: str
    actor_id: str | None
    actor_email: str | None
    api_key_id: str | None
    action: str
    resource_type: str
    resource_id: str | None
    metadata: dict[str, Any]
    ip: str | None
    user_agent: str | None
    created_at: str


class AuditLogListResponse(TypedDict):
    entries: list[AuditLogEntry]
    total: int | None
    next_cursor: str | None


class EmbeddingPreset(TypedDict):
    id: str
    name: str
    provider: EmbeddingProvider
    model: str
    base_url: str | None
    dimension: int
    has_api_key: bool
    created_at: str
    updated_at: str


class CreateEmbeddingPresetBody(TypedDict):
    name: str
    provider: EmbeddingProvider
    model: str
    api_key: str
    dimension: int
    base_url: NotRequired[str | None]


class UpdateEmbeddingPresetBody(TypedDict, total=False):
    name: str
    provider: EmbeddingProvider
    model: str
    api_key: str
    base_url: str | None
    dimension: int


class EmbeddingPresetListResponse(TypedDict):
    presets: list[EmbeddingPreset]
    total: int


class McpServer(TypedDict):
    id: str
    title: str
    server_name: str
    collection: str | None
    key_prefix: str
    last_used_at: str | None
    created_at: str
    updated_at: str


class CreateMcpServerBody(TypedDict):
    title: str
    server_name: str
    collection: NotRequired[str]


class UpdateMcpServerBody(TypedDict, total=False):
    title: str
    server_name: str
    collection: str


class TestEmbeddingCredentialsBody(TypedDict):
    provider: EmbeddingProvider
    model: str
    api_key: str
    base_url: NotRequired[str | None]


class CreateMcpServerResponse(McpServer):
    api_key: str


class McpServerListResponse(TypedDict):
    servers: list[McpServer]
    total: int
