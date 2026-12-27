import { NextRequest } from "next/server";
import { describe, expect, it } from "vitest";
import { config, proxy } from "./proxy";

function request(path: string, cookie?: string) {
  return new NextRequest(`http://localhost:3000${path}`, {
    headers: cookie ? { cookie } : {},
  });
}

describe("proxy", () => {
  it("sends visitors without a session cookie to the login page", () => {
    const response = proxy(request("/"));

    expect(response.status).toBe(307);
    expect(response.headers.get("location")).toBe(
      "http://localhost:3000/login",
    );
  });

  it("remembers the shared page that the visitor wanted to see", () => {
    expect(proxy(request("/shared/sets/abc")).headers.get("location")).toBe(
      "http://localhost:3000/login?next=%2Fshared%2Fsets%2Fabc",
    );
  });

  it.each(["/login", "/register", "/reset-password"])(
    "lets everybody open %s",
    (path) => {
      const response = proxy(request(path));

      expect(response.headers.get("location")).toBeNull();
      expect(response.headers.get("x-middleware-next")).toBe("1");
    },
  );

  it("lets visitors with a session cookie through", () => {
    const response = proxy(request("/", "granata_session=token"));

    expect(response.headers.get("location")).toBeNull();
    expect(response.headers.get("x-middleware-next")).toBe("1");
  });

  it("does not run for the API proxy, static assets and icons", () => {
    expect(config.matcher).toEqual([
      "/((?!api|_next/static|_next/image|favicon.ico|icon.svg|apple-icon.png).*)",
    ]);
  });
});
