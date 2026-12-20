export type FieldErrors = Record<string, string[]>;

export interface APIErrorDetails {
  code?: string;
  errors?: FieldErrors;
  retryAfter?: number;
}

export class BigRAGError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "BigRAGError";
  }
}

export class APIError extends BigRAGError {
  readonly status: number;
  readonly code: string | undefined;
  readonly errors: FieldErrors;
  readonly retryAfter: number | undefined;

  constructor(status: number, message: string, details: APIErrorDetails = {}) {
    super(message);
    this.name = "APIError";
    this.status = status;
    this.code = details.code;
    this.errors = details.errors ?? {};
    this.retryAfter = details.retryAfter;
  }
}

export class APIConnectionError extends BigRAGError {
  constructor(message: string = "Connection error") {
    super(message);
    this.name = "APIConnectionError";
  }
}

export class APITimeoutError extends BigRAGError {
  constructor(message: string = "Request timed out") {
    super(message);
    this.name = "APITimeoutError";
  }
}

export class BadRequestError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(400, message, details);
    this.name = "BadRequestError";
  }
}

export class AuthenticationError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(401, message, details);
    this.name = "AuthenticationError";
  }
}

export class PermissionDeniedError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(403, message, details);
    this.name = "PermissionDeniedError";
  }
}

export class NotFoundError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(404, message, details);
    this.name = "NotFoundError";
  }
}

export class MethodNotAllowedError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(405, message, details);
    this.name = "MethodNotAllowedError";
  }
}

export class ConflictError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(409, message, details);
    this.name = "ConflictError";
  }
}

export class PayloadTooLargeError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(413, message, details);
    this.name = "PayloadTooLargeError";
  }
}

export class UnprocessableEntityError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(422, message, details);
    this.name = "UnprocessableEntityError";
  }

  get fields(): FieldErrors {
    return this.errors;
  }
}

export class RateLimitError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(429, message, details);
    this.name = "RateLimitError";
  }
}

export class InternalServerError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(500, message, details);
    this.name = "InternalServerError";
  }
}

export class BadGatewayError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(502, message, details);
    this.name = "BadGatewayError";
  }
}

export class ServiceUnavailableError extends APIError {
  constructor(message: string, details?: APIErrorDetails) {
    super(503, message, details);
    this.name = "ServiceUnavailableError";
  }
}

export class QueueFullError extends ServiceUnavailableError {
  constructor(message: string, details?: APIErrorDetails) {
    super(message, details);
    this.name = "QueueFullError";
  }
}

export function errorForStatus(
  status: number,
  message: string,
  details: APIErrorDetails = {},
): APIError {
  switch (status) {
    case 400:
      return new BadRequestError(message, details);
    case 401:
      return new AuthenticationError(message, details);
    case 403:
      return new PermissionDeniedError(message, details);
    case 404:
      return new NotFoundError(message, details);
    case 405:
      return new MethodNotAllowedError(message, details);
    case 409:
      return new ConflictError(message, details);
    case 413:
      return new PayloadTooLargeError(message, details);
    case 422:
      return new UnprocessableEntityError(message, details);
    case 429:
      return new RateLimitError(message, details);
    case 500:
      return new InternalServerError(message, details);
    case 502:
      return new BadGatewayError(message, details);
    case 503:
      return details.code === "queue_full"
        ? new QueueFullError(message, details)
        : new ServiceUnavailableError(message, details);
    default:
      return new APIError(status, message, details);
  }
}
