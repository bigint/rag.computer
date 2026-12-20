import type { AccessLogEntry } from "@/lib/api/types";

export const ACCESS_ACTIONS = [
  "query.run",
  "query.batch",
  "query.multi",
  "vectors.upsert",
  "vectors.delete",
  "evaluation.run",
  "chat.generate",
  "chat.question_suggestions.read",
  "chat.question_suggestions.generate"
];

export const METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE"];

export const STATUS_FAMILIES = ["2xx", "3xx", "4xx", "5xx"];

export const principalOf = (entry: AccessLogEntry): string => {
  if (entry.api_key_name) return entry.api_key_name;
  if (entry.actor_email) return entry.actor_email;
  if (entry.api_key_id) return "An API key";
  return "Anonymous";
};

export const authOf = (entry: AccessLogEntry): string => {
  switch (entry.auth_method) {
    case "session":
      return "Session";
    case "api_key":
      return "API key";
    case null:
    case "":
      return "None";
    default:
      return entry.auth_method;
  }
};
