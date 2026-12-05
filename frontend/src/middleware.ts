import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

/**
 * Authentication cookies are issued by the Go API host and are HttpOnly.
 * In split frontend/API deployments they are not necessarily visible to the
 * frontend host's middleware. Do not gate routes here or infer user roles.
 * AuthProvider resolves the session through GET /auth/me; the Go API enforces
 * authorization on every protected operation.
 */
export function middleware(_request: NextRequest) {
  return NextResponse.next();
}

export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico).*)"],
};
