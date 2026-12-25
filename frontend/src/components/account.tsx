import Link from "next/link";
import { InviteButton } from "@/components/auth/invite-button";
import { LogoutButton } from "@/components/auth/logout-button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { getCurrentUser } from "@/lib/auth/session";

/** The account card of the logged-in user. Reads the session, so it needs a Suspense boundary. */
export async function Account() {
  const user = await getCurrentUser();
  return (
    <Card className="w-full max-w-sm">
      <CardHeader>
        <CardTitle>Granata</CardTitle>
        <CardDescription>Signed in as {user.username}</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <Link href="/practice" className="font-medium underline">
          Practice your lineups
        </Link>
        <Link href="/quiz" className="font-medium underline">
          Map quiz
        </Link>
        <Link href="/progress" className="font-medium underline">
          Your progress
        </Link>
        <Link href="/maps" className="font-medium underline">
          Browse the maps
        </Link>
        <Link href="/sets" className="font-medium underline">
          Your sets
        </Link>
        <Link href="/teams" className="font-medium underline">
          Your teams
        </Link>
        <Link href="/demos" className="font-medium underline">
          Your demos
        </Link>
        <InviteButton />
        <LogoutButton />
      </CardContent>
    </Card>
  );
}
