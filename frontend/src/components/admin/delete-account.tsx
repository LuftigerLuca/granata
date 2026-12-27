"use client";

import { useRouter } from "next/navigation";
import { useId, useState } from "react";
import { ConfirmAction } from "@/components/confirm-action";
import { Field, FieldLabel } from "@/components/ui/field";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import type { Account } from "@/lib/admin/queries";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";

/** The value of the choice to delete the content. All others are ids of accounts. */
const DELETE = "delete";

interface DeleteAccountProps {
  account: Account;
  /** Who can get the content, the preselected one first. */
  others: Account[];
}

/** Deletes an account after asking what happens to its content. */
export function DeleteAccount({ account, others }: DeleteAccountProps) {
  const router = useRouter();
  const id = useId();
  const [chosen, setChosen] = useState<string>();
  // Somebody else can have deleted the chosen account in the meantime.
  const choices = [...others.map((other) => other.id), DELETE];
  const content = chosen && choices.includes(chosen) ? chosen : choices[0];

  return (
    <ConfirmAction
      trigger="Delete"
      triggerLabel={`Delete ${account.username}`}
      title={`Delete ${account.username}?`}
      description={`The account is deleted for good, with its demos, favorites and open invitations. It has ${contentOf(account)}.`}
      action="Delete account"
      onConfirm={() =>
        callApi(() =>
          createApiClient().DELETE("/admin/users/{id}", {
            params: {
              path: { id: account.id },
              query:
                content === DELETE
                  ? { content: "delete" }
                  : { content: "transfer", recipient: content },
            },
          }),
        )
      }
      onDone={() => router.refresh()}
    >
      <Field>
        <FieldLabel htmlFor={id}>Lineups, sets and strats</FieldLabel>
        <NativeSelect
          id={id}
          className="w-full"
          value={content}
          onChange={(event) => setChosen(event.target.value)}
        >
          {others.map((other) => (
            <NativeSelectOption key={other.id} value={other.id}>
              {`Transfer to ${other.username}`}
            </NativeSelectOption>
          ))}
          <NativeSelectOption value={DELETE}>
            Delete them as well
          </NativeSelectOption>
        </NativeSelect>
      </Field>
      {content === DELETE && (
        <p className="text-sm">
          The lineups also vanish from the sets and strats of other users, and
          their screenshots are deleted.
        </p>
      )}
    </ConfirmAction>
  );
}

const amount = (n: number, noun: string) => `${n} ${noun}${n === 1 ? "" : "s"}`;

/** How much an account has, such as "1 lineup, 2 sets and 0 strats". */
export function contentOf({ lineups, sets, strats }: Account) {
  return `${amount(lineups, "lineup")}, ${amount(sets, "set")} and ${amount(strats, "strat")}`;
}
