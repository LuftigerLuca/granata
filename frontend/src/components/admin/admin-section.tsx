"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { buttonVariants } from "@/components/ui/button";

const SECTIONS = [
  { name: "Accounts", href: "/admin" },
  { name: "Invitations", href: "/admin/invitations" },
  { name: "Demos and storage", href: "/admin/demos" },
  { name: "Maps and tags", href: "/admin/content" },
];

/**
 * A page of the admin area with the way to the others. It is rendered with the data of the
 * page, so nobody sees it who may not read that.
 */
export function AdminSection({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  const pathname = usePathname();
  return (
    <>
      <nav aria-label="Admin">
        <ul className="flex flex-wrap gap-1">
          {SECTIONS.map(({ name, href }) => (
            <li key={href}>
              <Link
                href={href}
                aria-current={pathname === href ? "page" : undefined}
                className={buttonVariants({
                  variant: pathname === href ? "secondary" : "ghost",
                })}
              >
                {name}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
      <h1>{title}</h1>
      {children}
    </>
  );
}
