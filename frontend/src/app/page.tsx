import { Suspense } from "react";
import { Account } from "@/components/account";

export default function Home() {
  return (
    <main className="flex flex-1 items-center justify-center p-6">
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <Account />
      </Suspense>
    </main>
  );
}
