import { field } from "@/lib/api/action";
import { post } from "@/lib/api/client";
import type { LoginInput, SetupInput } from "@/lib/api/types";

export const signIn = (form: FormData): Promise<void> => {
  return post("/v1/auth/login", {
    email: field(form, "email"),
    password: field(form, "password")
  } satisfies LoginInput);
};

export const setUp = (form: FormData): Promise<void> => {
  return post("/v1/auth/setup", {
    setup_code: field(form, "setup_code").trim(),
    display_name: field(form, "display_name").trim(),
    email: field(form, "email").trim(),
    password: field(form, "password")
  } satisfies SetupInput);
};

export const PROVIDERS = [
  ["openai", "OpenAI"],
  ["openai_compatible", "OpenAI-compatible"],
  ["cohere", "Cohere"],
  ["voyage", "Voyage"]
] as const;

export type Provider = (typeof PROVIDERS)[number][0];

export const createPreset = (form: FormData): Promise<void> => {
  const provider = field(form, "provider");
  const baseUrl = field(form, "base_url").trim();
  return post("/v1/admin/embedding-presets", {
    name: field(form, "name").trim(),
    provider,
    model: field(form, "model").trim(),
    api_key: field(form, "api_key"),
    base_url: provider === "openai_compatible" && baseUrl ? baseUrl : null,
    dimension: Number(field(form, "dimension"))
  });
};
