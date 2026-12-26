import Link from "next/link";
import { QuizRound } from "@/components/quiz/quiz-round";
import { NO_FILTERS } from "@/lib/lineups/filters";
import { getLineups } from "@/lib/lineups/queries";
import { getMaps } from "@/lib/maps";
import { pickRandom } from "@/lib/quiz/pick";

/** The number of lineups in one round. */
const ROUND_SIZE = 10;

/** A round with random lineups that the visitor added or started to learn. Reads the session, so it needs a Suspense boundary. */
export async function QuizContent() {
  const [lineups, maps] = await Promise.all([
    getLineups(undefined, NO_FILTERS),
    getMaps(),
  ]);
  // Only the maps with a radar that are active can be asked for.
  const questions = lineups.flatMap((lineup) => {
    // The round can count as reviews, so it leaves out what the visitor did not choose to learn.
    if (lineup.owner && lineup.progress?.status === "new") {
      return [];
    }
    const map = maps.find((m) => m.slug === lineup.map);
    return map?.layers.some((layer) => layer.radar) ? [{ lineup, map }] : [];
  });
  if (questions.length === 0) {
    return (
      <div className="flex max-w-prose flex-col gap-2 text-center">
        <p className="font-medium">There is nothing to ask yet.</p>
        <p className="text-sm text-muted-foreground">
          The quiz asks for the throw positions of your lineups and of those
          that you started to learn.
        </p>
        <Link href="/maps" className="text-sm underline">
          Browse the maps
        </Link>
      </div>
    );
  }
  const round = pickRandom(questions, ROUND_SIZE);
  return (
    // Other questions are another round.
    <QuizRound
      key={round.map(({ lineup }) => lineup.id).join()}
      questions={round}
    />
  );
}
