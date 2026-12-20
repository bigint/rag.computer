from __future__ import annotations

from collections.abc import Callable

FieldErrors = dict[str, list[str]]


class BigRAGError(Exception):
    pass


class APIError(BigRAGError):
    status: int
    code: str | None
    errors: FieldErrors
    retry_after: float | None

    def __init__(
        self,
        status: int,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(message)
        self.status = status
        self.code = code
        self.errors = errors or {}
        self.retry_after = retry_after

    @property
    def message(self) -> str:
        return str(self)


class BadRequestError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(400, message, code, errors=errors, retry_after=retry_after)


class AuthenticationError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(401, message, code, errors=errors, retry_after=retry_after)


class PermissionDeniedError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(403, message, code, errors=errors, retry_after=retry_after)


class NotFoundError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(404, message, code, errors=errors, retry_after=retry_after)


class MethodNotAllowedError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(405, message, code, errors=errors, retry_after=retry_after)


class ConflictError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(409, message, code, errors=errors, retry_after=retry_after)


class PayloadTooLargeError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(413, message, code, errors=errors, retry_after=retry_after)


class UnprocessableEntityError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(422, message, code, errors=errors, retry_after=retry_after)

    @property
    def fields(self) -> FieldErrors:
        return self.errors


class RateLimitError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(429, message, code, errors=errors, retry_after=retry_after)


class InternalServerError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(500, message, code, errors=errors, retry_after=retry_after)


class BadGatewayError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(502, message, code, errors=errors, retry_after=retry_after)


class ServiceUnavailableError(APIError):
    def __init__(
        self,
        message: str,
        code: str | None = None,
        *,
        errors: FieldErrors | None = None,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(503, message, code, errors=errors, retry_after=retry_after)


class QueueFullError(ServiceUnavailableError):
    pass


class APIConnectionError(BigRAGError):
    def __init__(self, message: str = "Connection error") -> None:
        super().__init__(message)


class APITimeoutError(BigRAGError):
    def __init__(self, message: str = "Request timed out") -> None:
        super().__init__(message)


_STATUS_MAP: dict[int, Callable[..., APIError]] = {
    400: BadRequestError,
    401: AuthenticationError,
    403: PermissionDeniedError,
    404: NotFoundError,
    405: MethodNotAllowedError,
    409: ConflictError,
    413: PayloadTooLargeError,
    422: UnprocessableEntityError,
    429: RateLimitError,
    500: InternalServerError,
    502: BadGatewayError,
    503: ServiceUnavailableError,
}


def error_for_status(
    status: int,
    message: str,
    code: str | None = None,
    *,
    errors: FieldErrors | None = None,
    retry_after: float | None = None,
) -> APIError:
    if status == 503 and code == "queue_full":
        return QueueFullError(message, code, errors=errors, retry_after=retry_after)
    cls = _STATUS_MAP.get(status)
    if cls is not None:
        return cls(message, code, errors=errors, retry_after=retry_after)
    return APIError(status, message, code, errors=errors, retry_after=retry_after)
