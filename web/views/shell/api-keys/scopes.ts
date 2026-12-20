export type Access = "full" | "read" | "write" | "custom";

export const fullAccess = "*:*";

export const accessScopes: Record<Exclude<Access, "custom">, string[]> = {
  full: [fullAccess],
  read: ["collection:read", "document:read", "query:read", "chat:read"],
  write: [
    "collection:read",
    "document:read",
    "document:upload",
    "query:read",
    "chat:write"
  ]
};

export const accessNames: Record<Access, string> = {
  full: "Full access",
  read: "Read only",
  write: "Read and upload",
  custom: "Custom"
};

export const accessHints: Record<Access, string> = {
  full: "Everything this API allows a key to do.",
  read: "List collections and documents, search and chat.",
  write: "Read only, plus uploading documents and saving chats.",
  custom: "Pick each scope yourself."
};

export const scopeGroups: {
  resource: string;
  label: string;
  actions: string[];
}[] = [
  {
    resource: "collection",
    label: "Collections",
    actions: ["read", "write", "delete"]
  },
  {
    resource: "document",
    label: "Documents",
    actions: ["read", "upload", "delete"]
  },
  { resource: "query", label: "Search", actions: ["read"] },
  { resource: "chat", label: "Chat", actions: ["read", "write"] },
  {
    resource: "vector",
    label: "Vectors",
    actions: ["read", "write", "delete"]
  },
  { resource: "audit", label: "Audit log", actions: ["read"] }
];
