import { render, screen } from "@testing-library/svelte";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import App from "./App.svelte";
import type { RunSummary } from "./client";

// A plain function, not vi.fn: vitest's spy leaves the rejection of a failing call unhandled.
let respond: () => Promise<unknown>;
vi.mock("./client", () => ({ client: { GET: () => respond() } }));

const run: RunSummary = {
  id: "r1",
  startedAt: "2026-12-24T10:00:00Z",
  gitCommit: "0123456789abcdef",
  gitDirty: true,
  model: "sonnet",
  repeats: 3,
  passedCount: 3,
  caseRunCount: 4,
  costUsd: 0.5,
  usdInr: null,
} as RunSummary;

const ok = { response: { status: 200 } };

describe("App", () => {
  beforeEach(() => localStorage.setItem("whetstone-token", "saved-token"));

  it("lists the runs", async () => {
    respond = async () => ({ ...ok, data: [run] });
    render(App);

    expect(await screen.findByText("3/4")).toBeInTheDocument();
    expect(screen.getByText("01234567")).toBeInTheDocument();
    expect(screen.getByText("$0.500")).toBeInTheDocument();
  });

  it("says when there are no runs", async () => {
    respond = async () => ({ ...ok, data: [] });
    render(App);

    expect(await screen.findByText(/No runs yet/)).toBeInTheDocument();
  });

  it("says when the server refuses", async () => {
    respond = async () => ({ response: { status: 500 }, error: {} });
    render(App);

    expect(await screen.findByText("The server refused the request.")).toBeInTheDocument();
  });

  it("says when the server is unreachable", async () => {
    respond = async () => {
      throw new Error("down");
    };
    render(App);

    expect(await screen.findByText("Could not reach the server.")).toBeInTheDocument();
  });

  it("asks for the token when none is saved, then lists the runs", async () => {
    localStorage.clear();
    respond = async () => ({ ...ok, data: [run] });
    render(App);

    await userEvent.type(screen.getByLabelText("Token"), "my-token");
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));

    expect(await screen.findByText("3/4")).toBeInTheDocument();
    expect(localStorage.getItem("whetstone-token")).toBe("my-token");
  });

  it("forgets a refused token and asks again", async () => {
    respond = async () => ({ response: { status: 401 }, error: {} });
    render(App);

    expect(await screen.findByText("The token was refused. Enter it again.")).toBeInTheDocument();
    expect(screen.getByLabelText("Token")).toBeInTheDocument();
    expect(localStorage.getItem("whetstone-token")).toBeNull();
  });
});
