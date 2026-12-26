"use client";

import { useRouter } from "next/navigation";
import { ConfirmAction } from "@/components/confirm-action";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { Team } from "@/lib/teams/schema";

/** Deletes the team for its owner; the other members can leave it. */
export function LeaveTeam({ team, userId }: { team: Team; userId: string }) {
  const router = useRouter();
  const onDone = () => {
    router.push("/teams");
    router.refresh();
  };
  const path = { id: team.id };

  if (team.role === "owner") {
    return (
      <ConfirmAction
        trigger="Delete team"
        title="Delete this team?"
        description={`“${team.name}” is deleted for good, for all of its members. Everybody keeps their own sets and lineups.`}
        action="Delete"
        onConfirm={() =>
          callApi(() =>
            createApiClient().DELETE("/teams/{id}", { params: { path } }),
          )
        }
        onDone={onDone}
      />
    );
  }
  return (
    <ConfirmAction
      trigger="Leave team"
      title="Leave this team?"
      description={`Only the owner of “${team.name}” can add you again. Your sets and lineups leave the team with you.`}
      action="Leave"
      onConfirm={() =>
        callApi(() =>
          createApiClient().DELETE("/teams/{id}/members/{userId}", {
            params: { path: { ...path, userId } },
          }),
        )
      }
      onDone={onDone}
    />
  );
}
