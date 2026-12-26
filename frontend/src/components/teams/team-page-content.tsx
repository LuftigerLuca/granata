import Link from "next/link";
import { SetLinks } from "@/components/sets/set-links";
import { AddMember } from "@/components/teams/add-member";
import { LeaveTeam } from "@/components/teams/leave-team";
import { TeamForm } from "@/components/teams/team-form";
import { TeamMembers } from "@/components/teams/team-members";
import { getCurrentUser } from "@/lib/auth/session";
import { getSets } from "@/lib/sets/queries";
import { getTeam, getTeams } from "@/lib/teams/queries";
import { TEAM_ROLES } from "@/lib/teams/schema";

/** The visitor's teams as links. Reads the session, so it needs a Suspense boundary. */
export async function TeamList() {
  const teams = await getTeams();
  if (teams.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">You are in no team yet.</p>
    );
  }
  return (
    <ul className="grid gap-2">
      {teams.map((team) => (
        <li key={team.id}>
          <Link
            href={`/teams/${team.id}`}
            className="block rounded-lg border px-4 py-3 hover:bg-muted"
          >
            <span className="block font-medium break-words">{team.name}</span>
            <span className="text-sm text-muted-foreground">
              {team.memberCount === 1
                ? "1 member"
                : `${team.memberCount} members`}{" "}
              · {TEAM_ROLES[team.role]}
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

/** One team with its sets and members. Reads the session, so it needs a Suspense boundary. */
export async function TeamContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  const [{ team, members }, user, sets] = await Promise.all([
    getTeam(id),
    getCurrentUser(),
    getSets(),
  ]);
  const shared = sets.filter((set) => set.team?.id === team.id);
  return (
    <>
      <div>
        <Link href="/teams" className="text-sm text-muted-foreground underline">
          Teams
        </Link>
        <h1 className="text-2xl font-semibold tracking-tight break-words">
          {team.name}
        </h1>
      </div>
      <section aria-label="Sets" className="flex flex-col gap-4">
        <h2 className="text-lg font-semibold">Sets</h2>
        {shared.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            There are no sets yet. The owner of a set can share it on its page.
          </p>
        ) : (
          <SetLinks sets={shared} />
        )}
      </section>
      <section aria-label="Members" className="flex flex-col gap-4">
        <h2 className="text-lg font-semibold">Members</h2>
        <TeamMembers team={team} members={members} />
      </section>
      {team.role === "owner" && (
        <>
          <section aria-label="Add a member" className="flex flex-col gap-4">
            <h2 className="text-lg font-semibold">Add a member</h2>
            <AddMember teamId={team.id} />
          </section>
          <section aria-label="Settings" className="flex flex-col gap-4">
            <h2 className="text-lg font-semibold">Settings</h2>
            {/* A renamed team starts a fresh form. */}
            <TeamForm key={team.name} team={team} />
          </section>
        </>
      )}
      <LeaveTeam team={team} userId={user.id} />
    </>
  );
}
