import { ApiError } from "@/lib/api/client";
import type { Status } from "@/lib/api/types";

export type Check = { ok: boolean; code?: string; message: string };

export const checkOf = (outcome: Status | unknown, failed: boolean): Check => {
  if (!failed) {
    const said = (outcome as Status | undefined)?.message;
    return { ok: true, message: said ?? "The provider answered." };
  }
  if (outcome instanceof ApiError) {
    const body = outcome.body as { code?: unknown } | undefined;
    const code = typeof body?.code === "string" ? body.code : undefined;
    const fields = outcome.fields;
    const first = fields
      ? Object.entries(fields)
          .map(([name, list]) => `${name} ${list.join(", ")}`)
          .join("; ")
      : undefined;
    return {
      ok: false,
      code,
      message: first ?? outcome.said ?? "The check failed. Try again."
    };
  }
  return { ok: false, message: "The check failed. Try again." };
};
