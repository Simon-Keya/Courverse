#!/usr/bin/env python3
"""Fail-closed validation for the production Compose environment file."""
from __future__ import annotations

import ipaddress
import re
import sys
from pathlib import Path
from urllib.parse import urlsplit, parse_qs


def read_env(path: Path) -> dict[str, str]:
    values: dict[str, str] = {}
    for number, raw in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("export "):
            line = line[7:].lstrip()
        if "=" not in line:
            raise ValueError(f"line {number}: expected KEY=VALUE")
        key, value = line.split("=", 1)
        key = key.strip()
        value = value.strip()
        if not re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", key):
            raise ValueError(f"line {number}: invalid environment variable name")
        if len(value) >= 2 and value[0] == value[-1] and value[0] in "\"'":
            value = value[1:-1]
        values[key] = value
    return values


def main() -> int:
    if len(sys.argv) != 2:
        print("Usage: python3 deploy/validate-production-env.py deploy/.env.production", file=sys.stderr)
        return 2
    env_path = Path(sys.argv[1]).resolve()
    if not env_path.is_file():
        print("ERROR: production environment file does not exist", file=sys.stderr)
        return 2
    try:
        env = read_env(env_path)
    except (OSError, ValueError) as exc:
        print(f"ERROR: cannot parse production environment file: {exc}", file=sys.stderr)
        return 2

    errors: list[str] = []

    def require(name: str) -> str:
        value = env.get(name, "").strip()
        if not value:
            errors.append(f"{name} is required")
        elif re.search(r"(REPLACE|CHANGE_ME|CHANGEME|EXAMPLE\.COM|DB_HOST|URL_ENCODED_PASSWORD)", value, re.I):
            errors.append(f"{name} still contains a template placeholder")
        return value

    def https_url(name: str, path_required: bool = False) -> str:
        value = require(name)
        if not value:
            return value
        parsed = urlsplit(value)
        if parsed.scheme != "https" or not parsed.netloc or parsed.username or parsed.password or parsed.query and name in {"NEXT_PUBLIC_SITE_URL", "APP_BASE_URL"}:
            errors.append(f"{name} must be an absolute HTTPS URL without embedded credentials")
        if path_required and not parsed.path.rstrip("/").endswith("/api/v1"):
            errors.append(f"{name} must include the /api/v1 API prefix")
        if not path_required and name in {"NEXT_PUBLIC_SITE_URL", "APP_BASE_URL"} and parsed.path not in ("", "/"):
            errors.append(f"{name} must be an origin without a path")
        return value

    database_url = require("DATABASE_URL")
    if database_url:
        parsed_db = urlsplit(database_url)
        if parsed_db.scheme not in ("postgres", "postgresql") or not parsed_db.hostname or not parsed_db.path.strip("/"):
            errors.append("DATABASE_URL must be a PostgreSQL connection URL")
        db_query = parse_qs(parsed_db.query)
        sslmode = db_query.get("sslmode", [""])[0].lower()
        if sslmode not in ("verify-full", "verify-ca"):
            errors.append("DATABASE_URL must use sslmode=verify-full or sslmode=verify-ca")
        if db_query.get("sslrootcert", [""])[0] != "/run/secrets/postgres-ca.pem":
            errors.append("DATABASE_URL sslrootcert must point to /run/secrets/postgres-ca.pem")

    ca_file = require("POSTGRES_CA_FILE")
    if ca_file:
        ca_path = Path(ca_file)
        if not ca_path.is_absolute():
            ca_path = env_path.parent / ca_path
        if not ca_path.is_file() or not ca_path.stat().st_size or not ca_path.exists():
            errors.append("POSTGRES_CA_FILE must point to an existing non-empty CA certificate")
        elif not ca_path.read_bytes()[:64].startswith(b"-----BEGIN CERTIFICATE-----"):
            errors.append("POSTGRES_CA_FILE must be a PEM certificate")
        elif not (ca_path.stat().st_mode & 0o004):
            errors.append("POSTGRES_CA_FILE must be world-readable by the non-root API/worker containers (for example chmod 644)")

    access = require("ACCESS_TOKEN_SECRET")
    outbox = require("OUTBOX_ENCRYPTION_KEY")
    if access and len(access) < 32:
        errors.append("ACCESS_TOKEN_SECRET must contain at least 32 characters")
    if outbox and len(outbox) < 32:
        errors.append("OUTBOX_ENCRYPTION_KEY must contain at least 32 characters")
    if access and outbox and access == outbox:
        errors.append("ACCESS_TOKEN_SECRET and OUTBOX_ENCRYPTION_KEY must be different")

    if env.get("APP_ENV", "production").lower() != "production":
        errors.append("APP_ENV must be production")
    if env.get("COOKIE_SECURE", "").lower() != "true":
        errors.append("COOKIE_SECURE must be true")
    if env.get("COOKIE_SAME_SITE", "lax").lower() not in ("lax", "strict", "none"):
        errors.append("COOKIE_SAME_SITE must be lax, strict or none")
    if env.get("COOKIE_SAME_SITE", "lax").lower() == "none" and env.get("COOKIE_SECURE", "").lower() != "true":
        errors.append("SameSite=None requires COOKIE_SECURE=true")
    if env.get("COOKIE_DOMAIN", "").strip():
        require("COOKIE_DOMAIN")

    cors = require("CORS_ALLOWED_ORIGINS")
    if cors:
        for origin in cors.split(","):
            parsed = urlsplit(origin.strip())
            if parsed.scheme != "https" or not parsed.netloc or parsed.path or parsed.query or parsed.fragment or parsed.username or "*" in parsed.netloc:
                errors.append("CORS_ALLOWED_ORIGINS must contain exact HTTPS origins only")
                break

    https_url("NEXT_PUBLIC_API_URL", path_required=True)
    site_url = https_url("NEXT_PUBLIC_SITE_URL")
    app_url = https_url("APP_BASE_URL")
    if site_url and app_url and urlsplit(site_url).netloc != urlsplit(app_url).netloc:
        errors.append("APP_BASE_URL must use the same public origin as NEXT_PUBLIC_SITE_URL")

    proxy_cidrs = require("TRUSTED_PROXY_CIDRS")
    if proxy_cidrs:
        for cidr in proxy_cidrs.split(","):
            try:
                ipaddress.ip_network(cidr.strip(), strict=False)
            except ValueError:
                errors.append("TRUSTED_PROXY_CIDRS must contain valid comma-separated CIDRs")
                break

    smtp_host = require("SMTP_HOST")
    smtp_from = require("SMTP_FROM")
    if smtp_from and "@" not in smtp_from:
        errors.append("SMTP_FROM must be a valid sender address")
    try:
        port = int(env.get("SMTP_PORT", "587"))
        if not 1 <= port <= 65535:
            raise ValueError
    except ValueError:
        errors.append("SMTP_PORT must be between 1 and 65535")
    if env.get("SMTP_REQUIRE_TLS", "true").lower() != "true":
        errors.append("SMTP_REQUIRE_TLS must be true")
    if bool(env.get("SMTP_USERNAME")) != bool(env.get("SMTP_PASSWORD")):
        errors.append("SMTP_USERNAME and SMTP_PASSWORD must be configured together")
    if env.get("SMTP_USERNAME", "").strip():
        require("SMTP_USERNAME")
        require("SMTP_PASSWORD")

    storage_keys = ("STORAGE_ENDPOINT", "STORAGE_BUCKET", "STORAGE_ACCESS_KEY", "STORAGE_SECRET_KEY", "CLAMAV_ADDRESS")
    storage_configured = any(env.get(key, "").strip() for key in storage_keys)
    if storage_configured:
        for key in storage_keys:
            require(key)
        if env.get("STORAGE_PUBLIC_ENDPOINT", "").strip():
            require("STORAGE_PUBLIC_ENDPOINT")
        if env.get("STORAGE_USE_SSL", "").lower() != "true":
            errors.append("STORAGE_USE_SSL must be true when asset storage is enabled")
        for key in ("STORAGE_ENDPOINT", "STORAGE_PUBLIC_ENDPOINT"):
            value = env.get(key, "").strip()
            if value and ("/" in value or "@" in value or " " in value or "://" in value):
                errors.append(f"{key} must be a hostname without scheme or path")

    stripe_values = ("STRIPE_SECRET_KEY", "STRIPE_WEBHOOK_SECRET")
    stripe_enabled = bool(env.get("STRIPE_ENABLED_COUNTRIES", "").strip() or env.get("STRIPE_ENABLED_CURRENCIES", "").strip())
    stripe_credentials = [bool(env.get(key, "").strip()) for key in stripe_values]
    if any(stripe_credentials) and not all(stripe_credentials):
        errors.append("STRIPE_SECRET_KEY and STRIPE_WEBHOOK_SECRET must be configured together")
    if any(stripe_credentials):
        require("STRIPE_SECRET_KEY")
        require("STRIPE_WEBHOOK_SECRET")
    if stripe_enabled and not all(stripe_credentials):
        errors.append("Stripe country/currency allowlists require both Stripe credentials")
    if bool(env.get("STRIPE_ENABLED_COUNTRIES", "").strip()) != bool(env.get("STRIPE_ENABLED_CURRENCIES", "").strip()):
        errors.append("STRIPE_ENABLED_COUNTRIES and STRIPE_ENABLED_CURRENCIES must be configured together")
    for key in ("STRIPE_SUCCESS_URL", "STRIPE_CANCEL_URL"):
        https_url(key)
    countries = env.get("STRIPE_ENABLED_COUNTRIES", "").strip()
    currencies = env.get("STRIPE_ENABLED_CURRENCIES", "").strip()
    if countries and any(not re.fullmatch(r"[A-Z]{2}", item.strip()) for item in countries.split(",")):
        errors.append("STRIPE_ENABLED_COUNTRIES must contain comma-separated uppercase ISO alpha-2 codes")
    if currencies and any(not re.fullmatch(r"[A-Z]{3}", item.strip()) for item in currencies.split(",")):
        errors.append("STRIPE_ENABLED_CURRENCIES must contain comma-separated uppercase ISO 4217 codes")

    paystack_keys = ("PAYSTACK_SECRET_KEY", "PAYSTACK_WEBHOOK_SECRET", "PAYSTACK_REDIRECT_URL")
    paystack_configured = any(env.get(key, "").strip() for key in paystack_keys)
    if paystack_configured:
        for key in paystack_keys:
            require(key)
        https_url("PAYSTACK_REDIRECT_URL")

    if errors:
        print("Production environment validation FAILED:")
        for error in dict.fromkeys(errors):
            print(f"- {error}")
        return 1
    print("Production environment validation PASSED. No secret values were displayed.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
