import Link from "next/link";
import { buttonVariants } from "@/components/ui/button";
import { cn } from "@/lib/utils";

/** The way to practice what is due today. */
export function DueLineups({ due }: { due: number }) {
  if (due === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nothing to practice today.
      </p>
    );
  }
  return (
    <Link href="/practice" className={cn(buttonVariants(), "h-11 px-4")}>
      {due === 1 ? "Practice 1 due lineup" : `Practice ${due} due lineups`}
    </Link>
  );
}
