"use client";

import { Star } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { Button } from "@/components/ui/button";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { Lineup } from "@/lib/lineups/schema";

/** The star that makes a lineup a favorite of the visitor. Nothing for a lineup shared by link. */
export function LineupFavorite({ lineup }: { lineup: Lineup }) {
  return (
    lineup.favorite !== undefined && (
      <FavoriteButton
        id={lineup.id}
        title={lineup.title}
        favorite={lineup.favorite}
      />
    )
  );
}

function FavoriteButton({
  id,
  title,
  favorite,
}: {
  id: string;
  title: string;
  favorite: boolean;
}) {
  const router = useRouter();
  // Shows a change at once. What the server says later replaces it.
  const [current, setCurrent] = useState(favorite);
  const [stored, setStored] = useState(favorite);
  const [error, setError] = useState<string | null>(null);
  if (stored !== favorite) {
    setStored(favorite);
    setCurrent(favorite);
  }

  async function toggle() {
    setError(null);
    setCurrent(!current);
    const outcome = await callApi(() =>
      createApiClient().PUT("/lineups/{id}/favorite", {
        params: { path: { id } },
        body: { favorite: !current },
      }),
    );
    if (!outcome.ok) {
      setError(outcome.message);
      setCurrent(stored);
      return;
    }
    router.refresh();
  }

  return (
    <div className="flex shrink-0 flex-col items-end gap-2">
      <Button
        variant="ghost"
        size="icon"
        aria-label={`Favorite ${title}`}
        aria-pressed={current}
        onClick={toggle}
      >
        <Star className={current ? "fill-primary text-primary" : undefined} />
      </Button>
      <FormError message={error} />
    </div>
  );
}
