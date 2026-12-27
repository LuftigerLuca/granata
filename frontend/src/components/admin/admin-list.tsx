import type { ReactNode } from "react";

/** A list of what admins manage. Rows instead of a table, so that it fits on a phone. */
export function AdminList({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) {
  return (
    <ul aria-label={label} className="flex flex-col gap-3">
      {children}
    </ul>
  );
}

export function AdminRow({
  name,
  badges,
  details,
  actions,
  children,
}: {
  name: string;
  badges?: ReactNode;
  details?: ReactNode;
  actions?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <li
      aria-label={name}
      className="flex flex-col gap-3 rounded-lg border bg-card p-4"
    >
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="flex min-w-0 flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <p className="min-w-0 font-medium break-all">{name}</p>
            {badges}
          </div>
          <div className="text-sm break-words text-muted-foreground">
            {details}
          </div>
        </div>
        <div className="flex flex-wrap gap-2">{actions}</div>
      </div>
      {children}
    </li>
  );
}
