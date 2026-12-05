"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { MailCheck, Loader2 } from "lucide-react";
import { authApi } from "@/api/modules/auth";

type VerificationState = "waiting" | "verifying" | "verified" | "failed";

export default function VerifyEmailPage() {
  const searchParams = useSearchParams();
  const token = searchParams.get("token");
  const email = searchParams.get("email");
  const [state, setState] = useState<VerificationState>(token ? "verifying" : "waiting");
  const [message, setMessage] = useState("");
  const verificationStarted = useRef(false);

  useEffect(() => {
    if (!token || verificationStarted.current) return;
    verificationStarted.current = true;
    let active = true;
    authApi.verifyEmail(token)
      .then((result) => {
        if (!active) return;
        setMessage(result.message);
        setState("verified");
      })
      .catch((error: unknown) => {
        if (!active) return;
        const detail =
          error && typeof error === "object" && "message" in error
            ? String((error as { message: unknown }).message)
            : "This verification link is invalid or has expired.";
        setMessage(detail);
        setState("failed");
      });
    return () => { active = false; };
  }, [token]);

  return (
    <div className="text-center">
      <span className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-primary-light text-primary">
        {state === "verifying" ? <Loader2 className="h-7 w-7 animate-spin" /> : <MailCheck className="h-7 w-7" />}
      </span>
      <h1 className="mt-5 font-heading text-2xl font-bold text-text">
        {state === "verified" ? "Email verified" : state === "failed" ? "Verification unsuccessful" : state === "verifying" ? "Verifying your email" : "Check your inbox"}
      </h1>
      <p className="mt-2 text-sm text-text-secondary">
        {state === "waiting"
          ? <>We sent a verification link{email ? <> to <span className="font-medium text-text">{email}</span></> : ""}. Open that link to activate your account.</>
          : state === "verifying"
            ? "Please wait while we verify your email address."
            : message}
      </p>
      <Link href="/login" className="mt-8 inline-flex h-10 w-full items-center justify-center rounded-btn bg-primary px-5 text-sm font-semibold text-white shadow-sm transition-colors hover:bg-primary-hover">
        {state === "verified" ? "Continue to sign in" : "Return to sign in"}
      </Link>
      <p className="mt-6 text-sm text-text-secondary">
        Need another account?{" "}
        <Link href="/register" className="font-semibold text-primary hover:text-primary-hover">Register</Link>
      </p>
    </div>
  );
}
