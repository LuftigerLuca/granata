---
name: solve-ticket
description: Solves a Vikunja ticket of project 9 ("GRANATA") with the same steps every time, from reading the ticket to a verified local commit, and on request on to the pull request and the merge.
argument-hint: "<ticket number>"
disable-model-invocation: true
---

# Solve a ticket

Ticket: $ARGUMENTS

The number is the one shown in Vikunja (`51` means `#51`), not the internal task id. Without a number, ask for it. Solve one ticket per run.

Part 1 runs up to a local commit and stops there. Push, pull request and merge belong to part 2 and happen only when the user asks for them.

`AGENTS.md` holds the rules and the commands; this skill only sets the order. Talk to the user in their language. The repo stays English, the ticket German.

## Part 1: up to the local commit

### 1. Prepare

- Find the task in project 9 whose `index` is the ticket number, and read it with its description, comments, relations and buckets. Use its `id` for all further calls. Check the title: the wrong task must not be moved.
- Run `git fetch` and look at the working tree, the branches and the pull requests.
- **Stop and ask** if there are uncommitted changes, the ticket is already done, or a ticket it builds on is not merged.
- If there is already a branch or pull request for the ticket, continue there instead of starting again.

### 2. Clarify

- Read the affected code, the ADRs and the docs. Compare the ticket with them: tickets can be outdated.
- Work through "Offene Punkte" and "Vor dem Start prüfen". Settle yourself what can be looked up or measured.
- Show a short plan: approach, affected areas, order, tests.
- **Ask only** if a decision is left to the user: an open point, a contradiction between ticket and code, a new dependency, or anything else that needs an ADR. Give a recommendation. Otherwise start right away.
- One ticket is one pull request. If it is too large for that, propose a split before starting.

### 3. Start

- Move the ticket to "in progress": `do_action` with `task_bucket_update` and `{project: 9, view: 44, bucket: 34, task_id}`. `tasks_update` with `bucket_id` does not move it. Check the column with `tasks_read` and `expand: ["buckets"]`.
- Create the branch `<type>/<short-slug>` from the current `origin/main`. The type is the one of the later commit (`feat`, `fix`, `chore`, ...).

### 4. Implement

- API changes start in `api/openapi.yaml`, then regenerate both sides.
- Write the tests together with the code, including the Playwright test if the ticket asks for one.
- Update the README, `docs/` and the ADRs where the change affects them.
- Stay within the scope. Things found along the way go into the report, not into the diff.

### 5. Verify

- Run all checks from `AGENTS.md` for backend and frontend: generated code, lint, format, vet, typecheck, tests. Apply the backend coverage gate the way `.github/workflows/ci.yml` does.
- A new coverage exclusion is the last resort and needs a justification.
- Run all Playwright tests against a freshly built stack, as described below.

**The end-to-end stack** runs in its own Compose project, so that the data of the local stack survives. Never run `down -v` on the project `granata`. Export these variables in the same shell call as every `docker compose` and `pnpm test:e2e` command, because the tests call `docker compose exec` themselves:

```sh
export COMPOSE_PROJECT_NAME=granata-e2e
docker compose up -d --build --wait
(cd frontend && pnpm test:e2e)
docker compose down -v
```

If port 3000 or 8080 is taken, do not stop what is running there. Write an override file outside the repo and export two more variables, with absolute paths:

```yaml
services:
  backend:
    ports: !override ["127.0.0.1:8180:8080"]
  frontend:
    ports: !override ["127.0.0.1:3100:3000"]
```

```sh
export COMPOSE_FILE=<repo>/compose.yaml:<override file>
export E2E_BASE_URL=http://localhost:3100
```

Take the stack down at the end, also after a failure.

### 6. Review

- Run the `code-review` skill with the level `medium` on the whole change against `origin/main`, including uncommitted and new files.
- Fix the real problems. Name findings that are left as they are, with the reason.
- Repeat the checks that the fixes affect.

### 7. Compare with the ticket

Go through every acceptance criterion and the Definition of Done one by one. Each gets a status and evidence (a test, a place in the code, a result):

- **met**
- **deviates**: solved differently, with the reason
- **open**: not done or not checked, e.g. a manual test in Safari

Finish what is open and can be done. Never call something met that was not checked.

### 8. Commit and stop

- Commit locally in the style of the history: Conventional Commits, English, the body says why. No Claude attribution.
- Report briefly: what changed, the criteria with their status, the results of the checks, decisions, deviations and things found along the way.
- Stop here. Do not push.

## Part 2: only on request

"push" or "PR" covers only the first section. The merge needs its own request.

### Push and pull request

- Fetch first. If `main` has moved on and conflicts, rebase and repeat the affected checks.
- Push the branch and open a pull request against `main`. The title is the commit subject. No Claude attribution. The body has these sections; leave out empty ones:

```markdown
<One or two sentences on the result.> Implements Vikunja ticket #<number>.

## What changes

## How

## Good to know
<Decisions, deviations, open criteria, new dependencies, migrations, coverage exclusions>

## Tests
```

- Wait for the CI. Fix failures at their cause and push again until `backend`, `frontend` and `e2e` are green. Do not just rerun a flaky test, look into it.
- Report the link and the state, then stop.

### Merge

- Merge only if all required checks are green for the latest commit and no review thread is open. Use a squash merge without Claude attribution, and confirm that the pull request is merged.
- Then update the ticket:
  1. Tick the criteria that are met. Read the description again as HTML and change nothing but the state of the checkboxes. Deviating and open criteria stay unticked.
  2. Add a short German comment: the pull request, decisions made, deviations and open criteria.
  3. Set `done: true`, which moves the ticket to "Done". Check it.
- Deploying to the server is not part of this skill.

If Vikunja cannot be reached, say so and list the updates that are missing.
