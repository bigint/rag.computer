export type Role = "admin" | "member";

export type AuthMethod = "session" | "api_key";

export interface SetupStatusResponse {
  needs_setup: boolean;
  version: string;
}

export interface LoginBody {
  email: string;
  password: string;
}

export interface SetupBody {
  setup_code: string;
  email: string;
  password: string;
  display_name: string;
}

export interface ChangePasswordBody {
  current_password: string;
  new_password: string;
}

export interface User {
  id: string;
  email: string;
  display_name: string;
  role: Role;
  last_login_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface SessionResponse {
  user: User;
}

export interface WhoamiResponse {
  authenticated: boolean;
  auth_method: AuthMethod;
  user_id: string | null;
  user_email: string;
  display_name: string;
  role: Role;
  api_key_id: string | null;
  api_key_name: string | null;
  scopes: string[] | null;
  collection: string | null;
  tenant: string | null;
  mcp: boolean;
}

export interface PreferencesResponse {
  data: Record<string, unknown>;
}
