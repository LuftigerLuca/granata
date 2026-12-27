"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { AdminList, AdminRow } from "@/components/admin/admin-list";
import { contentOf, DeleteAccount } from "@/components/admin/delete-account";
import { RenameDialog } from "@/components/admin/rename-dialog";
import { FormError } from "@/components/auth/form-error";
import { ConfirmAction } from "@/components/confirm-action";
import { CopyField } from "@/components/copy-field";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { Account } from "@/lib/admin/queries";
import { callApi } from "@/lib/api/call";
import { createApiClient } from "@/lib/api/client";
import type { components } from "@/lib/api/schema";
import { useOrigin } from "@/lib/origin";

interface AccountListProps {
  accounts: Account[];
  /** The id of the admin who looks at the list. */
  me: string;
}

/** All accounts with everything that admins can do with them. */
export function AccountList({ accounts, me }: AccountListProps) {
  // Content of a deleted account goes to the admin who deletes it, unless they choose otherwise.
  const recipients = [
    ...accounts.filter(({ id }) => id === me),
    ...accounts.filter(({ id }) => id !== me),
  ];
  return (
    <AdminList label="Accounts">
      {accounts.map((account) => (
        <AccountRow
          key={account.id}
          account={account}
          own={account.id === me}
          others={recipients.filter(({ id }) => id !== account.id)}
        />
      ))}
    </AdminList>
  );
}

function AccountRow({
  account,
  own,
  others,
}: {
  account: Account;
  own: boolean;
  others: Account[];
}) {
  const router = useRouter();
  const origin = useOrigin();
  const [token, setToken] = useState<string>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { id, username, admin, blocked } = account;

  const change = (body: components["schemas"]["AccountChange"]) =>
    callApi(() =>
      createApiClient().PATCH("/admin/users/{id}", {
        params: { path: { id } },
        body,
      }),
    );

  async function createLink() {
    setError(null);
    setBusy(true);
    const outcome = await callApi(() =>
      createApiClient().POST("/admin/users/{id}/password-reset", {
        params: { path: { id } },
      }),
    );
    setBusy(false);
    if (!outcome.ok) {
      setError(outcome.message);
      return;
    }
    setToken(outcome.data!.token);
  }

  return (
    <AdminRow
      name={username}
      badges={
        <>
          {own && <Badge variant="outline">You</Badge>}
          {admin && <Badge>Admin</Badge>}
          {blocked && <Badge variant="destructive">Blocked</Badge>}
        </>
      }
      details={
        <>
          <p>
            {`Since ${account.createdAt.slice(0, 10)}`}
            {account.invitedBy && `, invited by ${account.invitedBy}`}
          </p>
          <p>{contentOf(account)}</p>
        </>
      }
      actions={
        <>
          <Button
            variant="outline"
            aria-label={`Reset the password of ${username}`}
            disabled={busy}
            onClick={createLink}
          >
            Reset password
          </Button>
          <RenameDialog
            noun="account"
            name={username}
            description="The user logs in with the new name from now on. Copies of their content keep the old name."
            hint="3 to 32 characters: letters, digits and underscore."
            onRename={(name) => change({ username: name })}
          />
          <ConfirmAction
            trigger={admin ? "Remove admin" : "Make admin"}
            triggerLabel={
              admin
                ? `Remove ${username} as admin`
                : `Make ${username} an admin`
            }
            variant="outline"
            title={
              admin
                ? `Remove ${username} as admin?`
                : `Make ${username} an admin?`
            }
            description={
              admin
                ? "They can only change their own content then."
                : "Admins can change and delete the content and the accounts of everybody, also yours."
            }
            action={admin ? "Remove admin" : "Make admin"}
            onConfirm={() => change({ admin: !admin })}
            onDone={() => router.refresh()}
          />
          <ConfirmAction
            trigger={blocked ? "Unblock" : "Block"}
            triggerLabel={`${blocked ? "Unblock" : "Block"} ${username}`}
            variant="outline"
            title={`${blocked ? "Unblock" : "Block"} ${username}?`}
            description={
              blocked
                ? "They can log in again with their password."
                : "They are logged out everywhere and cannot log in any more. Their open invitations are revoked. Their content stays."
            }
            action={blocked ? "Unblock" : "Block"}
            onConfirm={() => change({ blocked: !blocked })}
            onDone={() => router.refresh()}
          />
          <DeleteAccount account={account} others={others} />
        </>
      }
    >
      <FormError message={error} />
      {token && (
        // The token follows a #, so that browsers do not send it to any server.
        <CopyField
          label={`Link for a new password of ${username}`}
          noun="link"
          value={`${origin}/reset-password#${token}`}
        >
          Send it to {username}. It works once and for 24 hours, and it is shown
          only now. An earlier link does not work any more.
        </CopyField>
      )}
    </AdminRow>
  );
}
