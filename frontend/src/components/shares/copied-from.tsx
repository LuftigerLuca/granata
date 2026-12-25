/** Says whose shared set a set is a copy of; nothing for one that is no copy. */
export function CopiedFrom({ owner }: { owner?: string }) {
  return (
    owner && (
      <p className="text-sm text-muted-foreground">Copied from {owner}</p>
    )
  );
}
