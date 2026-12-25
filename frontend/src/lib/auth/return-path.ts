/**
 * Only shared pages: they are opened from a link in a chat, often without a session.
 * The strict pattern also makes sure that the login never leads to another site.
 */
const SHARED_PAGE = /^\/shared\/(lineups|sets)\/[A-Za-z0-9/-]+$/;

/** The login page, which leads back to a shared page after the login. */
export function loginPath(from: string) {
  return SHARED_PAGE.test(from)
    ? `/login?next=${encodeURIComponent(from)}`
    : "/login";
}

/** Where to go after the login, given the query of the login page. */
export function returnPath(search: string) {
  const next = new URLSearchParams(search).get("next") ?? "";
  return SHARED_PAGE.test(next) ? next : "/";
}
