import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";
import { SESSION_COOKIE } from "@/lib/auth/constants";
import { loginPath } from "@/lib/auth/return-path";

const PUBLIC_PATHS = ["/login", "/register", "/reset-password"];

/**
 * Optimistic check: visitors without a session cookie are sent to the login
 * page before anything renders; the login leads back to a shared page. Whether the session is actually valid is
 * decided by getCurrentUser(), which asks the backend.
 */
export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const isPublic = PUBLIC_PATHS.includes(pathname);

  if (!isPublic && !request.cookies.has(SESSION_COOKIE)) {
    return NextResponse.redirect(new URL(loginPath(pathname), request.url));
  }
  return NextResponse.next();
}

export const config = {
  matcher: [
    "/((?!api|_next/static|_next/image|favicon.ico|icon.svg|apple-icon.png).*)",
  ],
};
