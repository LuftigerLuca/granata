import { Suspense } from "react";
import { QuizContent } from "@/components/quiz/quiz-page-content";

export default function QuizPage() {
  return (
    <main className="flex flex-1 flex-col items-center gap-4 p-4 sm:p-6">
      <h1 className="text-2xl font-semibold tracking-tight">Map quiz</h1>
      <Suspense fallback={<p className="text-muted-foreground">Loading…</p>}>
        <QuizContent />
      </Suspense>
    </main>
  );
}
