import { cn } from "@/lib/utils";

/**
 * The logo: a grenade with a G cut into it. It is decoration next to the name of the app.
 * `src/app/icon.svg` is a simpler version of it for the small icon of a browser tab.
 */
export function Logo({ className }: { className?: string }) {
  return (
    <svg
      aria-hidden
      data-logo
      viewBox="0 0 64 64"
      className={cn("size-8 shrink-0", className)}
    >
      {/* the lever and the ring of the pin */}
      <path d="M23 5h15l13 10v13h-5V18l-7-5H23z" className="fill-foreground" />
      <circle
        cx={15}
        cy={11}
        r={6.5}
        strokeWidth={3.5}
        className="fill-none stroke-foreground"
      />
      <path
        d="M22 18h18v5l10 9v18L39 61H23L12 50V32l10-9z"
        className="fill-primary"
      />
      <path
        d="M40 35.5H27l-5 5v7l5 5h13v-9h-8"
        strokeWidth={5}
        className="fill-none stroke-primary-foreground"
      />
    </svg>
  );
}
