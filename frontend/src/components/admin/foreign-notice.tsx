import { Alert, AlertDescription } from "@/components/ui/alert";

/** Tells an admin that they are about to change what belongs to somebody else. */
export function ForeignNotice({
  kind,
  owner,
}: {
  kind: "lineup" | "set" | "strat";
  /** Absent when it belongs to the visitor. */
  owner?: string;
}) {
  return (
    owner && (
      <Alert role="note">
        <AlertDescription className="break-words">
          {`This ${kind} belongs to ${owner}. You can change it because you are an admin.`}
        </AlertDescription>
      </Alert>
    )
  );
}
