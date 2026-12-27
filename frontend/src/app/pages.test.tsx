import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("@/components/home/home-content", () => ({
  HomeContent: () => <p>home content</p>,
}));
vi.mock("@/components/demos/demos-page-content", () => ({
  DemosContent: () => <p>demo list</p>,
  DemoContent: () => <p>demo throws</p>,
  DemoStratContent: () => <p>strat from a demo</p>,
}));
vi.mock("@/components/maps/map-list", () => ({
  MapList: () => <p>map list</p>,
}));
vi.mock("@/components/maps/map-page-content", () => ({
  MapPageContent: () => <p>map content</p>,
}));
vi.mock("@/components/lineups/lineup-page-content", () => ({
  NewLineupContent: () => <p>new lineup</p>,
  EditLineupContent: () => <p>edit lineup</p>,
  LineupContent: () => <p>lineup details</p>,
}));
vi.mock("@/components/sets/set-page-content", () => ({
  NewSet: () => <p>set form</p>,
  SetList: () => <p>set list</p>,
  SetContent: () => <p>set details</p>,
  EditSetContent: () => <p>edit set</p>,
}));
vi.mock("@/components/strats/strat-page-content", () => ({
  NewStrat: () => <p>strat form</p>,
  StratList: () => <p>strat list</p>,
  StratContent: () => <p>strat details</p>,
  EditStratContent: () => <p>edit strat</p>,
}));
vi.mock("@/components/strats/strat-print-content", () => ({
  StratPrintContent: () => <p>strat on paper</p>,
}));
vi.mock("@/components/shares/shared-page-content", () => ({
  SharedLineupContent: () => <p>shared lineup</p>,
  SharedSetContent: () => <p>shared set</p>,
  SharedSetLineupContent: () => <p>lineup of a shared set</p>,
}));
vi.mock("@/components/admin/admin-page-content", () => ({
  AccountsContent: () => <p>accounts</p>,
  InvitationsContent: () => <p>invitations</p>,
  AllDemosContent: () => <p>all demos</p>,
  MapsAndTagsContent: () => <p>maps and tags</p>,
}));
vi.mock("@/components/auth/reset-password-form", () => ({
  ResetPasswordForm: () => <p>reset form</p>,
}));
vi.mock("@/components/auth/login-form", () => ({
  LoginForm: () => <p>login form</p>,
}));
vi.mock("@/components/auth/register-form", () => ({
  RegisterForm: () => <p>register form</p>,
}));

import Home from "./(app)/page";
import AccountsPage from "./(app)/admin/page";
import AllDemosPage from "./(app)/admin/demos/page";
import InvitationsPage from "./(app)/admin/invitations/page";
import MapsAndTagsPage from "./(app)/admin/content/page";
import DemoPage from "./(app)/demos/[id]/page";
import DemoStratPage from "./(app)/demos/[id]/strat/page";
import DemosPage from "./(app)/demos/page";
import EditLineupPage from "./(app)/lineups/[id]/edit/page";
import LineupPage from "./(app)/lineups/[id]/page";
import LoginPage from "./login/page";
import MapsPage from "./(app)/maps/page";
import MapPage from "./(app)/maps/[slug]/page";
import NewLineupPage from "./(app)/maps/[slug]/lineups/new/page";
import RegisterPage from "./register/page";
import ResetPasswordPage from "./reset-password/page";
import EditSetPage from "./(app)/sets/[id]/edit/page";
import SetPage from "./(app)/sets/[id]/page";
import SetsPage from "./(app)/sets/page";
import StratPrintPage from "./(print)/strats/[id]/print/page";
import EditStratPage from "./(app)/strats/[id]/edit/page";
import StratPage from "./(app)/strats/[id]/page";
import StratsPage from "./(app)/strats/page";
import SharedLineupPage from "./(app)/shared/lineups/[token]/page";
import SharedSetLineupPage from "./(app)/shared/sets/[token]/lineups/[lineupId]/page";
import SharedSetPage from "./(app)/shared/sets/[token]/page";

describe("pages", () => {
  it("the start page shows the maps and its content", () => {
    render(<Home />);
    expect(screen.getByText("map list")).toBeInTheDocument();
    expect(screen.getByText("home content")).toBeInTheDocument();
  });

  it("the login page shows the form and links to the registration", () => {
    render(<LoginPage />);

    expect(screen.getByText("login form")).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Create an account" }),
    ).toHaveAttribute("href", "/register");
  });

  it("the registration page shows the form and links to the login", () => {
    render(<RegisterPage />);

    expect(screen.getByText("register form")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute(
      "href",
      "/login",
    );
  });

  it.each([
    [ResetPasswordPage, "reset form"],
    [AccountsPage, "accounts"],
    [InvitationsPage, "invitations"],
    [AllDemosPage, "all demos"],
    [MapsAndTagsPage, "maps and tags"],
  ])("the pages around admins show their content (%#)", (Page, text) => {
    render(<Page />);

    expect(screen.getByText(text)).toBeInTheDocument();
  });

  it("the page of a demo shows its throws", () => {
    render(
      <DemoPage
        params={Promise.resolve({ id: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("demo throws")).toBeInTheDocument();
  });

  it("the maps page lists the maps", () => {
    render(<MapsPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Maps" }),
    ).toBeInTheDocument();
    expect(screen.getByText("map list")).toBeInTheDocument();
  });

  it("the map page shows the content of the map", () => {
    render(
      <MapPage
        params={Promise.resolve({ slug: "nuke" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("map content")).toBeInTheDocument();
  });

  it("the page for a new lineup shows its form", () => {
    render(
      <NewLineupPage
        params={Promise.resolve({ slug: "nuke" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("new lineup")).toBeInTheDocument();
  });

  it("the page of a lineup shows its details", () => {
    render(
      <LineupPage
        params={Promise.resolve({ id: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("lineup details")).toBeInTheDocument();
  });

  it("the edit page of a lineup shows its form", () => {
    render(
      <EditLineupPage
        params={Promise.resolve({ id: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("edit lineup")).toBeInTheDocument();
  });

  it("the demos page shows the demos", () => {
    render(<DemosPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Your demos" }),
    ).toBeInTheDocument();
    expect(screen.getByText("demo list")).toBeInTheDocument();
  });

  it("the sets page lists the sets and creates new ones", () => {
    render(<SetsPage />);

    expect(screen.getByText("set list")).toBeInTheDocument();
    expect(screen.getByText("set form")).toBeInTheDocument();
  });

  it("the strats page lists the strats and creates new ones", () => {
    render(
      <StratsPage
        params={Promise.resolve({})}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("strat list")).toBeInTheDocument();
    expect(screen.getByText("strat form")).toBeInTheDocument();
  });

  it.each([
    [SetPage, "set details"],
    [EditSetPage, "edit set"],
    [StratPage, "strat details"],
    [EditStratPage, "edit strat"],
    [StratPrintPage, "strat on paper"],
    [DemoStratPage, "strat from a demo"],
  ])(
    "the pages of a set, a strat or a round show their content (%#)",
    (Page, text) => {
      render(
        <Page
          params={Promise.resolve({ id: "1" })}
          searchParams={Promise.resolve({})}
        />,
      );

      expect(screen.getByText(text)).toBeInTheDocument();
    },
  );

  it.each([
    [SharedLineupPage, "shared lineup"],
    [SharedSetPage, "shared set"],
    [SharedSetLineupPage, "lineup of a shared set"],
  ])("the shared pages show their content (%#)", (Page, text) => {
    render(
      <Page
        params={Promise.resolve({ token: "abc", lineupId: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText(text)).toBeInTheDocument();
  });
});
