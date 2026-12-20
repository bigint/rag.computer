import type { IconName } from "./icon";

export type Place = {
  label: string;
  href: string;
  icon: IconName;
};

export const PLACES: (Place & { admin?: true })[] = [
  { label: "Overview", href: "/", icon: "overview" },
  { label: "Collections", href: "/collections", icon: "collections" },
  { label: "Chat", href: "/chat", icon: "chat" },
  { label: "Evaluations", href: "/evaluations", icon: "evaluations" },
  { label: "Models", href: "/models", icon: "models" },
  { label: "Connectors", href: "/connectors", icon: "connectors", admin: true },
  { label: "Webhooks", href: "/webhooks", icon: "webhooks", admin: true },
  { label: "API keys", href: "/api-keys", icon: "api_keys", admin: true },
  { label: "MCP servers", href: "/mcp-servers", icon: "mcp", admin: true },
  { label: "Usage", href: "/usage", icon: "usage" },
  { label: "Access log", href: "/access-log", icon: "access_log", admin: true },
  { label: "Audit log", href: "/audit", icon: "audit", admin: true },
  { label: "Users", href: "/users", icon: "users", admin: true },
  { label: "Settings", href: "/settings", icon: "settings" }
];

export const isCurrent = (href: string, pathname: string): boolean => {
  if (href === "/") return pathname === "/";
  return pathname === href || pathname.startsWith(`${href}/`);
};

export const placeFor = (pathname: string): Place | undefined => {
  return PLACES.find((place) => isCurrent(place.href, pathname));
};
