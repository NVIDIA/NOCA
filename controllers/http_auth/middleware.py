"""Bearer-token authentication middleware for Lumina tool services."""

from __future__ import annotations

import hmac
import os
from pathlib import Path
from typing import Iterable

from fastapi import Request
from fastapi.responses import JSONResponse


TOKEN_FILE_ENV = "NEMOCUA_SERVICE_AUTH_TOKEN_FILE"
PUBLIC_DOCS_ENV = "NEMOCUA_SERVICE_AUTH_PUBLIC_DOCS"
AUTH_HEADER = "authorization"
BEARER_PREFIX = "Bearer "
DOCS_PATHS = {
    "/docs",
    "/docs/oauth2-redirect",
    "/openapi.json",
    "/redoc",
}


def _public_docs_enabled() -> bool:
    return os.environ.get(PUBLIC_DOCS_ENV, "true").strip().lower() not in {
        "0",
        "false",
        "no",
        "off",
    }


def _load_tokens() -> list[str]:
    token_file = os.environ.get(TOKEN_FILE_ENV, "").strip()
    if not token_file:
        return []
    try:
        contents = Path(token_file).read_text(encoding="utf-8")
    except OSError:
        return []
    return [line.strip() for line in contents.splitlines() if line.strip()]


def _matches_any(candidate: str, tokens: Iterable[str]) -> bool:
    return any(hmac.compare_digest(candidate, token) for token in tokens)


async def require_service_auth(request: Request, call_next):
    if _public_docs_enabled() and request.url.path in DOCS_PATHS:
        return await call_next(request)

    tokens = _load_tokens()
    if not tokens:
        return JSONResponse(
            {"detail": "service authentication is not configured"},
            status_code=503,
        )

    authorization = request.headers.get(AUTH_HEADER, "")
    if not authorization.startswith(BEARER_PREFIX):
        return JSONResponse({"detail": "missing bearer authorization"}, status_code=401)

    token = authorization[len(BEARER_PREFIX) :].strip()
    if not token:
        return JSONResponse({"detail": "missing bearer authorization"}, status_code=401)
    if not _matches_any(token, tokens):
        return JSONResponse({"detail": "invalid bearer authorization"}, status_code=403)

    return await call_next(request)
