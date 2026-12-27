import Link from "next/link";
import { Suspense } from "react";
import { LogoutButton } from "@/components/auth/logout-button";
import { Logo } from "@/components/logo";
import {
  AdminLink,
  NavLinks,
  NavList,
} from "@/components/navigation/nav-links";
import { buttonVariants } from "@/components/ui/button";
import { findCurrentUser } from "@/lib/auth/session";
import { cn } from "@/lib/utils";

/** The way to every area of the app and out of it, on top of all pages behind the login. */
export function SiteHeader() {
  return (
    <header className="border-b bg-card px-4 py-2 sm:px-6">
      <a
        href="#content"
        className={cn(
          buttonVariants(),
          "sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50 focus:h-8 focus:px-2.5",
        )}
      >
        Skip to content
      </a>
      <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center gap-x-6 gap-y-2">
        <Link
          href="/"
          className="flex items-center gap-2 font-heading text-xl font-bold tracking-wider uppercase"
        >
          <Logo />
          Granata
        </Link>
        {/* Below the name and the account on a small screen, between them on a large one. */}
        <nav
          aria-label="Main"
          className="order-last w-full lg:order-none lg:w-auto"
        >
          {/* The path of a page with parameters is only known per request. */}
          <Suspense fallback={<NavList />}>
            <NavLinks />
          </Suspense>
        </nav>
        <div className="ml-auto flex min-w-0 flex-wrap items-center justify-end gap-3">
          <Suspense>
            <SignedInUser />
          </Suspense>
          <LogoutButton />
        </div>
      </div>
    </header>
  );
}

/** The name of the user, and for admins the way to their area. Reads the session, so it needs a Suspense boundary. */
export async function SignedInUser() {
  const user = await findCurrentUser();
  return (
    user && (
      <>
        {user.admin && <AdminLink />}
        <p className="max-w-40 truncate text-sm text-muted-foreground">
          <span className="sr-only">Signed in as </span>
          {user.username}
        </p>
      </>
    )
  );
}
