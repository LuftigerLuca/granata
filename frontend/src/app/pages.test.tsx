import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

vi.mock("@/components/home/home-content", () => ({
  HomeContent: () => <p>home content</p>,
}));
vi.mock("@/components/demos/demos-page-content", () => ({
  DemosContent: () => <p>demo list</p>,
  DemoContent: () => <p>demo throws</p>,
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
vi.mock("@/components/practice/practice-page-content", () => ({
  PracticeContent: () => <p>practice session</p>,
}));
vi.mock("@/components/progress/progress-page-content", () => ({
  ProgressContent: () => <p>progress overview</p>,
}));
vi.mock("@/components/quiz/quiz-page-content", () => ({
  QuizContent: () => <p>quiz round</p>,
}));
vi.mock("@/components/sets/set-page-content", () => ({
  SetList: () => <p>set list</p>,
  SetContent: () => <p>set details</p>,
  EditSetContent: () => <p>edit set</p>,
}));
vi.mock("@/components/shares/shared-page-content", () => ({
  SharedLineupContent: () => <p>shared lineup</p>,
  SharedSetContent: () => <p>shared set</p>,
  SharedSetLineupContent: () => <p>lineup of a shared set</p>,
}));
vi.mock("@/components/sets/set-form", () => ({
  SetForm: () => <p>set form</p>,
}));
vi.mock("@/components/teams/team-page-content", () => ({
  TeamList: () => <p>team list</p>,
  TeamContent: () => <p>team details</p>,
}));
vi.mock("@/components/teams/team-form", () => ({
  TeamForm: () => <p>team form</p>,
}));
vi.mock("@/components/auth/login-form", () => ({
  LoginForm: () => <p>login form</p>,
}));
vi.mock("@/components/auth/register-form", () => ({
  RegisterForm: () => <p>register form</p>,
}));

import Home from "./(app)/page";
import DemoPage from "./(app)/demos/[id]/page";
import DemosPage from "./(app)/demos/page";
import EditLineupPage from "./(app)/lineups/[id]/edit/page";
import LineupPage from "./(app)/lineups/[id]/page";
import LoginPage from "./login/page";
import MapsPage from "./(app)/maps/page";
import MapPage from "./(app)/maps/[slug]/page";
import NewLineupPage from "./(app)/maps/[slug]/lineups/new/page";
import PracticePage from "./(app)/practice/page";
import ProgressPage from "./(app)/progress/page";
import QuizPage from "./(app)/quiz/page";
import RegisterPage from "./register/page";
import EditSetPage from "./(app)/sets/[id]/edit/page";
import SetPage from "./(app)/sets/[id]/page";
import SetsPage from "./(app)/sets/page";
import SharedLineupPage from "./(app)/shared/lineups/[token]/page";
import SharedSetLineupPage from "./(app)/shared/sets/[token]/lineups/[lineupId]/page";
import SharedSetPage from "./(app)/shared/sets/[token]/page";
import TeamPage from "./(app)/teams/[id]/page";
import TeamsPage from "./(app)/teams/page";

describe("pages", () => {
  it("the start page shows its content", () => {
    render(<Home />);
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

  it("the page of a demo shows its throws", () => {
    render(
      <DemoPage
        params={Promise.resolve({ id: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("demo throws")).toBeInTheDocument();
  });

  it("the teams page lists the teams and offers a new one", () => {
    render(<TeamsPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Teams" }),
    ).toBeInTheDocument();
    expect(screen.getByText("team list")).toBeInTheDocument();
    expect(screen.getByText("team form")).toBeInTheDocument();
  });

  it("the page of a team shows its details", () => {
    render(
      <TeamPage
        params={Promise.resolve({ id: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText("team details")).toBeInTheDocument();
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

  it("the practice page shows the session", () => {
    render(<PracticePage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Practice" }),
    ).toBeInTheDocument();
    expect(screen.getByText("practice session")).toBeInTheDocument();
  });

  it("the demos page shows the demos", () => {
    render(<DemosPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Your demos" }),
    ).toBeInTheDocument();
    expect(screen.getByText("demo list")).toBeInTheDocument();
  });

  it("the progress page shows the overview", () => {
    render(<ProgressPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Your progress" }),
    ).toBeInTheDocument();
    expect(screen.getByText("progress overview")).toBeInTheDocument();
  });

  it("the quiz page shows the round", () => {
    render(<QuizPage />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Map quiz" }),
    ).toBeInTheDocument();
    expect(screen.getByText("quiz round")).toBeInTheDocument();
  });

  it("the sets page lists the sets and creates new ones", () => {
    render(<SetsPage />);

    expect(screen.getByText("set list")).toBeInTheDocument();
    expect(screen.getByText("set form")).toBeInTheDocument();
  });

  it.each([
    [SetPage, "set details"],
    [EditSetPage, "edit set"],
  ])("the pages of a set show their content (%#)", (Page, text) => {
    render(
      <Page
        params={Promise.resolve({ id: "1" })}
        searchParams={Promise.resolve({})}
      />,
    );

    expect(screen.getByText(text)).toBeInTheDocument();
  });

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
