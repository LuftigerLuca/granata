// The same limits as the backend (internal/lineups, internal/server); the backend stays the authority.
export const MAX_MEDIA = 5;
const MAX_BYTES = 10_000_000;
export const IMAGE_TYPES = ["image/png", "image/jpeg", "image/webp"];

/**
 * Where the browser finds the image. The backend only serves it to the owner, or to
 * everybody who is logged in under the path of a share (`/shared/lineups/<token>`).
 */
export function mediaUrl(
  lineupId: string,
  mediaId: string,
  sharedPath?: string,
) {
  return `/api${sharedPath ?? `/lineups/${lineupId}`}/media/${mediaId}`;
}

/** Why a file cannot be uploaded, or null. Spares the user an upload that would be refused. */
export function fileProblem({ type, size }: { type: string; size: number }) {
  if (!IMAGE_TYPES.includes(type)) {
    return "Choose a PNG, JPEG or WebP image.";
  }
  if (size > MAX_BYTES) {
    return "Choose an image of at most 10 MB.";
  }
  return null;
}
