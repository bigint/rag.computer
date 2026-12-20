import type { AuditLogEntry, JsonValue } from "@/lib/api/types";

const ACTIONS: Record<string, string> = {
  "api_key.create": "created the API key %",
  "api_key.delete": "deleted the API key %",
  "api_key.rotate": "rotated the API key %",
  "api_key.update": "changed the API key %",
  "auth.login": "signed in",
  "auth.login_failed": "failed to sign in as %",
  "auth.logout": "signed out",
  "auth.logout_all": "signed out everywhere",
  "auth.setup": "set up bigRAG",
  "collection.create": "created the collection %",
  "collection.delete": "deleted the collection %",
  "collection.truncate": "emptied the collection %",
  "collection.update": "changed the collection %",
  "document.batch_delete": "deleted documents from %",
  "document.batch_reprocess": "reprocessed documents in %",
  "document.batch_upload": "uploaded documents to %",
  "document.cancel": "cancelled processing of %",
  "document.delete": "deleted the document %",
  "document.reprocess": "reprocessed %",
  "document.upload": "uploaded %",
  "embedding_cache.purge": "purged the embedding cache",
  "embedding_preset.create": "created the embedding preset %",
  "embedding_preset.delete": "deleted the embedding preset %",
  "embedding_preset.update": "changed the embedding preset %",
  "instance_settings.reset": "reset settings",
  "instance_settings.update": "changed settings",
  "mcp_server.create": "created the MCP server %",
  "mcp_server.delete": "deleted the MCP server %",
  "mcp_server.rotate": "rotated the MCP server %",
  "mcp_server.update": "changed the MCP server %",
  "upload_session.cancel": "cancelled an upload to %",
  "upload_session.complete": "finished an upload to %",
  "upload_session.create": "started an upload to %",
  "upload_session.file": "uploaded %",
  "user.create": "added the user %",
  "user.delete": "removed the user %",
  "user.password_change": "changed their password",
  "user.update": "changed the user %",
  "webhook.create": "created the webhook %",
  "webhook.delete": "deleted the webhook %",
  "webhook.replay": "replayed a delivery of %",
  "webhook.test": "tested the webhook %",
  "webhook.update": "changed the webhook %"
};

const CONNECTOR =
  /^connector\.([a-z0-9]+)_source\.(create|update|delete|sync)$/;

const CONNECTOR_VERBS: Record<string, string> = {
  create: "added a %s source to %",
  update: "changed a %s source of %",
  delete: "removed a %s source from %",
  sync: "started a %s sync"
};

export const RESOURCES: Array<[string, string]> = [
  ["api_key", "API keys"],
  ["collection", "Collections"],
  ["connector_source", "Connector sources"],
  ["connector_sync_job", "Connector syncs"],
  ["document", "Documents"],
  ["embedding_cache", "Embedding cache"],
  ["embedding_preset", "Embedding presets"],
  ["instance_settings", "Settings"],
  ["mcp_server", "MCP servers"],
  ["upload_session", "Upload sessions"],
  ["user", "Users"],
  ["webhook", "Webhooks"]
];

export const AUDIT_ACTIONS = Object.keys(ACTIONS);

const NAME_KEYS = [
  "filename",
  "name",
  "title",
  "server_name",
  "email",
  "url",
  "collection"
];

export const textOf = (value: JsonValue | undefined): string => {
  if (value === null || value === undefined) return "";
  if (typeof value === "string") return value;
  if (Array.isArray(value)) return value.map(textOf).join(", ");
  return JSON.stringify(value);
};

const targetOf = (entry: AuditLogEntry): string => {
  for (const key of NAME_KEYS) {
    const text = textOf(entry.metadata[key]);
    if (text) return text;
  }
  return entry.resource_type.replaceAll("_", " ");
};

const phraseOf = (action: string): string | null => {
  const known = ACTIONS[action];
  if (known) return known;
  const connector = CONNECTOR.exec(action);
  if (!connector) return null;
  const [, slug = "", verb = ""] = connector;
  return (CONNECTOR_VERBS[verb] ?? "").replace("%s", slug.toUpperCase());
};

export type Sentence = {
  verb: string;
  target: string | null;
  rest: string;
  known: boolean;
};

export const sentenceOf = (entry: AuditLogEntry): Sentence => {
  const phrase = phraseOf(entry.action);
  if (!phrase) {
    return { verb: entry.action, target: null, rest: "", known: false };
  }
  const [before = "", after] = phrase.split("%");
  if (after === undefined) {
    return { verb: before, target: null, rest: "", known: true };
  }
  return { verb: before, target: targetOf(entry), rest: after, known: true };
};

export const actorOf = (entry: AuditLogEntry): string => {
  if (entry.actor_email) return entry.actor_email;
  if (entry.api_key_id) return "An API key";
  return "bigRAG";
};

export const isFailure = (action: string): boolean =>
  action.endsWith("_failed");
