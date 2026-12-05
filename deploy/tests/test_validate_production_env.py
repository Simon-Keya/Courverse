"""Regression tests for the fail-closed production environment validator."""
from __future__ import annotations

import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / "validate-production-env.py"


class ProductionEnvironmentValidatorTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory(prefix="courverse-env-test-")
        self.root = Path(self.temp.name)
        self.ca = self.root / "postgres-ca.pem"
        # The validator checks PEM framing and readability, not certificate trust.
        self.ca.write_text(
            "-----BEGIN CERTIFICATE-----\nTEST-ONLY-NOT-A-REAL-CERTIFICATE\n"
            "-----END CERTIFICATE-----\n",
            encoding="ascii",
        )
        self.ca.chmod(0o644)
        self.env_path = self.root / ".env.production"
        self.env = {
            "APP_ENV": "production",
            "DATABASE_URL": "postgresql://courverse:unit-test@db.example.test:5432/courverse?sslmode=verify-full&sslrootcert=/run/secrets/postgres-ca.pem",
            "POSTGRES_CA_FILE": str(self.ca),
            "ACCESS_TOKEN_SECRET": "unit-test-access-secret-value-0123456789",
            "OUTBOX_ENCRYPTION_KEY": "unit-test-outbox-key-value-9876543210",
            "COOKIE_SECURE": "true",
            "COOKIE_SAME_SITE": "lax",
            "CORS_ALLOWED_ORIGINS": "https://app.example.test",
            "NEXT_PUBLIC_API_URL": "https://api.example.test/api/v1",
            "NEXT_PUBLIC_SITE_URL": "https://app.example.test",
            "APP_BASE_URL": "https://app.example.test",
            "TRUSTED_PROXY_CIDRS": "10.20.0.0/24",
            "SMTP_HOST": "smtp.example.test",
            "SMTP_FROM": "Courverse <no-reply@example.test>",
            "SMTP_PORT": "587",
            "SMTP_REQUIRE_TLS": "true",
            "STRIPE_SUCCESS_URL": "https://app.example.test/certificates/success",
            "STRIPE_CANCEL_URL": "https://app.example.test/certificates/cancel",
        }

    def tearDown(self) -> None:
        self.temp.cleanup()

    def run_validator(self) -> subprocess.CompletedProcess[str]:
        self.env_path.write_text(
            "\n".join(f"{key}={value}" for key, value in self.env.items()) + "\n",
            encoding="utf-8",
        )
        return subprocess.run(
            [sys.executable, str(SCRIPT), str(self.env_path)],
            text=True,
            capture_output=True,
            check=False,
            env={**os.environ, "PYTHONDONTWRITEBYTECODE": "1"},
        )

    def test_accepts_valid_minimal_production_configuration_without_printing_secrets(self) -> None:
        result = self.run_validator()
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("Production environment validation PASSED", result.stdout)
        self.assertNotIn(self.env["ACCESS_TOKEN_SECRET"], result.stdout + result.stderr)
        self.assertNotIn(self.env["OUTBOX_ENCRYPTION_KEY"], result.stdout + result.stderr)

    def test_rejects_shared_or_short_application_secrets(self) -> None:
        self.env["ACCESS_TOKEN_SECRET"] = "short"
        self.env["OUTBOX_ENCRYPTION_KEY"] = "short"
        result = self.run_validator()
        self.assertEqual(result.returncode, 1)
        self.assertIn("ACCESS_TOKEN_SECRET must contain at least 32 characters", result.stdout)
        self.assertIn("OUTBOX_ENCRYPTION_KEY must contain at least 32 characters", result.stdout)

    def test_rejects_wildcard_cors_and_non_tls_database(self) -> None:
        self.env["CORS_ALLOWED_ORIGINS"] = "https://*.example.test"
        self.env["DATABASE_URL"] = "postgresql://courverse:unit-test@db.example.test:5432/courverse?sslmode=disable"
        result = self.run_validator()
        self.assertEqual(result.returncode, 1)
        self.assertIn("CORS_ALLOWED_ORIGINS must contain exact HTTPS origins only", result.stdout)
        self.assertIn("DATABASE_URL must use sslmode=verify-full or sslmode=verify-ca", result.stdout)

    def test_rejects_insecure_proxy_cookie_and_mismatched_site_origin(self) -> None:
        self.env["COOKIE_SECURE"] = "false"
        self.env["TRUSTED_PROXY_CIDRS"] = "not-a-cidr"
        self.env["APP_BASE_URL"] = "https://different.example.test"
        result = self.run_validator()
        self.assertEqual(result.returncode, 1)
        self.assertIn("COOKIE_SECURE must be true", result.stdout)
        self.assertIn("TRUSTED_PROXY_CIDRS must contain valid comma-separated CIDRs", result.stdout)
        self.assertIn("APP_BASE_URL must use the same public origin", result.stdout)

    def test_rejects_partial_payment_provider_configuration(self) -> None:
        self.env["PAYSTACK_SECRET_KEY"] = "sk_test_only"
        result = self.run_validator()
        self.assertEqual(result.returncode, 1)
        self.assertIn("PAYSTACK_WEBHOOK_SECRET is required", result.stdout)
        self.assertIn("PAYSTACK_REDIRECT_URL is required", result.stdout)

    def test_rejects_missing_certificate_file(self) -> None:
        self.env["POSTGRES_CA_FILE"] = str(self.root / "missing-ca.pem")
        result = self.run_validator()
        self.assertEqual(result.returncode, 1)
        self.assertIn("POSTGRES_CA_FILE must point to an existing non-empty CA certificate", result.stdout)


if __name__ == "__main__":
    unittest.main()
