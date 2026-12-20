import { randomId } from "@/lib/uuid";

export class ApiError extends Error {
  readonly said?: string;

  constructor(
    readonly status: number,
    readonly body: unknown
  ) {
    super(messageOf(body) ?? `The API answered ${status}.`);
    this.name = "ApiError";
    this.said = messageOf(body);
  }

  get fields(): Record<string, string[]> | undefined {
    const errors = objectOf(this.body)?.errors;
    if (this.status !== 422 || !objectOf(errors)) return undefined;
    const fields = errors as Record<string, string[]>;
    return Object.keys(fields).length > 0 ? fields : undefined;
  }
}

export const isStatus = (error: unknown, status: number): boolean => {
  return error instanceof ApiError && error.status === status;
};

const objectOf = (value: unknown): Record<string, unknown> | null => {
  return typeof value === "object" && value !== null && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : null;
};

const messageOf = (body: unknown): string | undefined => {
  const object = objectOf(body);
  for (const key of ["error", "detail"]) {
    const said = object?.[key];
    if (typeof said === "string" && said !== "") return said;
  }
  return undefined;
};

type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

type Query = Record<string, string | number | boolean | null | undefined>;

const withQuery = (path: string, query?: Query): string => {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(query ?? {})) {
    if (value !== undefined && value !== null)
      params.append(key, String(value));
  }
  const search = params.toString();
  return search === "" ? path : `${path}?${search}`;
};

const bodyOf = async (response: Response): Promise<unknown> => {
  const text = await response.text();
  if (text === "") return undefined;
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
};

export const call = async <T>(
  method: Method,
  path: string,
  { query, body }: { query?: Query; body?: unknown } = {}
): Promise<{ data: T; status: number }> => {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (method !== "GET") headers["Idempotency-Key"] = randomId();
  const response = await fetch(withQuery(path, query), {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
    credentials: "same-origin",
    redirect: "error"
  });
  const answer = await bodyOf(response);
  if (!response.ok) throw new ApiError(response.status, answer);
  return { data: answer as T, status: response.status };
};

const dataOf = async <T>(answer: Promise<{ data: T }>): Promise<T> =>
  (await answer).data;

export const get = <T>(path: string, query?: Query) =>
  dataOf(call<T>("GET", path, { query }));

export const post = <T = void>(path: string, body?: unknown) =>
  dataOf(call<T>("POST", path, { body }));

export const put = <T = void>(path: string, body?: unknown) =>
  dataOf(call<T>("PUT", path, { body }));

export const patch = <T = void>(path: string, body?: unknown) =>
  dataOf(call<T>("PATCH", path, { body }));

export const del = <T = void>(path: string) => dataOf(call<T>("DELETE", path));
