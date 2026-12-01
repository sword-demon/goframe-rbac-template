# Issue tracker: Local Markdown

Issues and specs for this repo live as markdown files under `.scratch/`.

## Conventions

- One feature per directory: `.scratch/<feature-slug>/`
- The spec is `.scratch/<feature-slug>/spec.md`
- Implementation issues are one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01`, never a single combined tickets file
- Triage state is recorded as a `Status:` line near the top of each issue file
- Category is recorded as a `Category:` line next to `Status:`; every file carries exactly one category
- Comments and conversation history append to the bottom of the file under a `## Comments` heading

## Triage vocabulary

Every issue carries exactly one category and one state. The canonical role names
and their meaning live in [triage-labels.md](triage-labels.md); this tracker
records them as file fields rather than as tracker labels.

| Field | Values |
| --- | --- |
| `Category:` | `bug` — something is broken; `enhancement` — new feature or improvement |
| `Status:` | `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix` |

Two additional values are specific to this tracker and sit outside the
five-state triage machine:

| Value | Meaning |
| --- | --- |
| `resolved` | Terminal: the work is done. Not the same as `wontfix` — never rewrite a finished ticket as `wontfix`. |
| `draft` | A spec that has not been reviewed yet. Specs use `Status:`/`Category:` without the bold markers the issue files use. |

`claimed` (see Wayfinding operations) marks an issue that is being worked on.

An unlabeled file — one with no `Status:` or `Category:` line — has never been
triaged and goes to `needs-triage` first.

## When a skill says "publish to the issue tracker"

Create a new file under `.scratch/<feature-slug>/` (creating the directory if needed).

## When a skill says "fetch the relevant ticket"

Read the file at the referenced path. The user will normally pass the path or the issue number directly.

## Wayfinding operations

- **Map**: `.scratch/<effort>/map.md`.
- **Child ticket**: `.scratch/<effort>/issues/NN-<slug>.md`, numbered from `01`.
- **Blocking**: a `Blocked by: NN, NN` line near the top.
- **Claim**: set `Status: claimed` before work.
- **Resolve**: append `## Answer` and set `Status: resolved`.
