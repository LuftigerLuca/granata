"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { FormError } from "@/components/auth/form-error";
import { ConfirmAction } from "@/components/confirm-action";
import { Badge } from "@/components/ui/badge";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import { valuesOf } from "@/lib/lineups/options";
import {
  MEMBER_ROLES,
  TEAM_ROLES,
  type Team,
  type TeamMember,
} from "@/lib/teams/schema";

interface TeamMembersProps {
  team: Team;
  members: TeamMember[];
}

/** The members of a team. The owner can change their roles and remove them. */
export function TeamMembers({ team, members }: TeamMembersProps) {
  const router = useRouter();
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function setRole(userId: string, role: keyof typeof MEMBER_ROLES) {
    setError(null);
    setBusy(true);
    const outcome = await callApi(() =>
      createApiClient().PUT("/teams/{id}/members/{userId}", {
        params: { path: { id: team.id, userId } },
        body: { role },
      }),
    );
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    router.refresh();
  }

  return (
    <div className="flex flex-col gap-3">
      <FormError message={error} />
      <ul aria-label="Members" className="grid gap-2">
        {members.map(({ userId, username, role }) => (
          <li
            key={userId}
            className="flex flex-wrap items-center gap-3 rounded-lg border bg-card px-4 py-3"
          >
            <span className="min-w-0 grow font-medium break-all">
              {username}
            </span>
            {team.role === "owner" && role !== "owner" ? (
              <>
                <NativeSelect
                  aria-label={`Role of ${username}`}
                  value={role}
                  disabled={busy}
                  onChange={(event) =>
                    void setRole(
                      userId,
                      event.target.value as keyof typeof MEMBER_ROLES,
                    )
                  }
                >
                  {valuesOf(MEMBER_ROLES).map((value) => (
                    <NativeSelectOption key={value} value={value}>
                      {MEMBER_ROLES[value]}
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
                <ConfirmAction
                  trigger="Remove"
                  triggerLabel={`Remove ${username}`}
                  variant="outline"
                  title={`Remove ${username}?`}
                  description={`${username} is not in “${team.name}” anymore. Their sets and lineups leave the team, too. You can add the user again.`}
                  action="Remove"
                  onConfirm={() =>
                    callApi(() =>
                      createApiClient().DELETE("/teams/{id}/members/{userId}", {
                        params: { path: { id: team.id, userId } },
                      }),
                    )
                  }
                  onDone={() => router.refresh()}
                />
              </>
            ) : (
              <Badge variant="secondary">{TEAM_ROLES[role]}</Badge>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}
