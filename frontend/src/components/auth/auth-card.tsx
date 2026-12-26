import type { ReactNode } from "react";
import { GrenadeIcon } from "@/components/lineups/grenade-symbol";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export function AuthCard({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children: ReactNode;
}) {
  return (
    <main className="flex flex-1 items-center justify-center p-6">
      <Card className="w-full max-w-sm border-t-2 border-primary">
        <CardHeader>
          <CardTitle>
            <h1 className="flex items-center gap-2">
              <GrenadeIcon type="he" />
              {title}
            </h1>
          </CardTitle>
          <CardDescription>{description}</CardDescription>
        </CardHeader>
        <CardContent>{children}</CardContent>
      </Card>
    </main>
  );
}
