"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** The areas of the app. The pages of a lineup belong to the maps, which lead to them. */
const AREAS = [
  { name: "Maps", href: "/maps", paths: ["/maps", "/lineups"] },
  { name: "Sets", href: "/sets", paths: ["/sets"] },
  { name: "Strats", href: "/strats", paths: ["/strats"] },
  { name: "Demos", href: "/demos", paths: ["/demos"] },
];

/** Links to all areas. The one that the visitor is in is marked. */
export function NavLinks() {
  return <NavList pathname={usePathname()} />;
}

/** The link to the area of the admins. */
export function AdminLink() {
  const pathname = usePathname();
  const inside = pathname === "/admin" || pathname.startsWith("/admin/");
  return (
    <Link
      href="/admin"
      aria-current={pathname === "/admin" ? "page" : inside || undefined}
      className={buttonVariants({ variant: inside ? "secondary" : "outline" })}
    >
      Admin
    </Link>
  );
}

/** The links for a path; without one, nothing is marked. */
export function NavList({ pathname }: { pathname?: string }) {
  return (
    // The text of the first link lines up with the page, not its padding.
    <ul className="-ml-2.5 flex flex-wrap gap-1 lg:ml-0">
      {AREAS.map(({ name, href, paths }) => {
        const inside = paths.some(
          (path) => pathname === path || pathname?.startsWith(`${path}/`),
        );
        return (
          <li key={href}>
            <Link
              href={href}
              aria-current={pathname === href ? "page" : inside || undefined}
              className={cn(
                buttonVariants({ variant: "ghost" }),
                "px-2.5 font-heading text-base font-semibold tracking-wide uppercase",
                // The bar tells the area apart without the color, too.
                inside &&
                  "bg-secondary text-primary shadow-[inset_0_-2px_0_var(--primary)] hover:text-primary dark:hover:bg-secondary",
              )}
            >
              {name}
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
