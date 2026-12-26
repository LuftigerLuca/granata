---
name: grill-me
description: Questions the user in a targeted way about a plan (ticket, feature, bug fix, proposal) until every open point is settled, then sums up the result. Use when the user says "grill me", wants to be questioned, or wants to sharpen a ticket together.
argument-hint: "[topic or ticket idea]"
---

# Grill me

Topic: $ARGUMENTS

The goal is a shared, complete understanding of the plan before anything is created or built. You ask the questions; the user makes the decisions.

## Process

1. **Pin down the topic.** If no topic is given and none follows from the conversation, ask for it first.
2. **Look it up yourself first.** Anything that can be answered from the code, the Git history, existing tickets (Vikunja project 9, "GRANATA"), `AGENTS.md`, the ADRs or the other docs, you settle yourself instead of asking. Briefly mention what you found when it saves or changes a question.
3. **Ask questions, one at a time.** Use `AskUserQuestion`. Each question
   - is about exactly one decision,
   - offers concrete answer options, your recommendation first with a short reason,
   - builds on the answers so far instead of working through a prepared list.
4. **Dig deeper.** Follow up on vague, contradictory or surprising answers. Point out conflicts with the existing code, the rules in `AGENTS.md`, the ADRs or earlier answers.
5. **Stop when nothing essential is left open.** No questions for their own sake; decide details with an obvious default yourself and list them as assumptions in the summary.
6. **Sum up.** Present the result in a structured way and have it confirmed.

## What the questions aim at

Pick what fits the topic, roughly in this order:

- **Problem and goal:** What is the problem today, for whom, and how do we know it is solved?
- **Scope:** What is included, and what explicitly is not?
- **Behaviour:** Normal case, edge cases, error cases, roles and permissions.
- **Data and interfaces:** New or changed fields, migrations, API changes (`api/openapi.yaml` comes first), existing data.
- **Dependencies and risks:** Affected places, order of work, what can break. Does it need a new dependency or a UI exception, and therefore an ADR?
- **Acceptance:** Concrete, testable acceptance criteria.

## Result for a ticket

Draft the ticket from the answers. Tickets are written in German, unlike everything inside the repo:

- **Title:** short, phrased as an outcome
- **Background:** problem and goal in two or three sentences
- **Scope / out of scope**
- **Acceptance criteria:** as a checklist
- **Definition of Done:** mirrors the rules in `AGENTS.md`; take the wording from existing tickets
- **Assumptions and open points**

Show the draft and create the ticket in Vikunja project 9 ("GRANATA") only after explicit confirmation. Ask for the labels if they are not clear. If Vikunja cannot be reached, print the ticket as Markdown and say that it was not created.
