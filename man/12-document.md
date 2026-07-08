# 12. Documentation Process

<!-- maintained-by: human+ai -->

This page describes how the PKB (`man/`) itself is generated, updated, and kept
fresh. Documentation is a **living artifact co-maintained by humans and AI**.

## Where docs live

- **`man/`** — this Project Knowledge Base (numbered pages `00`–`12`, `ai-guide`,
  appendices, `adr/`, `changes/`). Markdown; Sphinx-ready if scaffolded.
- **`docs/`** — pre-existing non-PKB design notes (`mdd-targets.md`,
  `phase2-webrtc-sfu.md`).
- **`openspec/`** — spec-driven change proposals and specs.
- **`AGENTS.md`** — contributor/agent onboarding and project rules (source of the
  conventions summarized here).
- **`README.md`** — user-facing quick start + architecture.

## Ownership model

- **Human** authors intent, decisions, and domain context (the "why"): ADRs,
  business goals, trade-offs.
- **AI** keeps mechanical facts current (file paths, dependency versions, repo
  map, API signatures, metric names) and flags drift.

Every page carries `<!-- maintained-by: human+ai -->` and a
`<!-- PKB-metadata -->` footer (`last_updated`, `commit`, `updated_by`,
`review_status`, `review_score`, `reviewed_by`, `confidentiality`).

## Update levels (cost-aware)

- **Level 1 — automatic (zero token)**: file paths, repo-map tree, dependency
  versions, index, metric-name lists, changelog drafts. Mechanical substitution.
- **Level 2 — LLM-assisted (low token)**: added/removed modules, API/protocol
  changes, workflow changes. Feed only the diff + affected page(s) + relevant
  snippets.
- **Level 3 — human-led**: ADRs, architectural rationale, product direction. The
  human supplies the "why"; AI formats and cross-links.

## Refresh workflow

1. Detect staleness by comparing each page's `commit` to `git rev-parse --short
   HEAD` and the count of commits touching relevant paths since then; also flag
   pages older than ~30 days.
2. Apply Level 1 mechanical refreshes first (repo map, tech stack, index).
3. Escalate to Level 2 only for the pages a change actually touched.
4. Record high-judgment decisions as ADRs under `man/adr/`.
5. Batch per PR / sprint / release rather than after every commit.

Because this project has an active protocol/domain, the highest-drift pages are
`04-repo-map.md`, `05-data-and-api.md`, `06-workflows.md`, and `03-tech-stack.md`
— refresh those first when code changes land.

## Protocol sync reminder

When the wire protocol changes, update **both** `internal/transport/envelope.go`
and `frontend/src/protocol.ts`, then refresh `05-data-and-api.md`.

## Sphinx / bilingual (optional)

This PKB is Markdown-first and renders as-is on GitHub. To publish HTML, add a
Sphinx scaffold (`conf.py`, `Makefile`, `pyproject.toml`) under `man/` and build
with `poetry install` then `make html`. Not yet scaffolded here.
`[NEEDS INPUT: run PKB init with --sphinx if HTML/bilingual output is desired.]`

<!-- PKB-metadata
last_updated: 2026-07-08
commit: uncommitted
updated_by: ai
review_status: pending
review_score: 0
reviewed_by:
confidentiality: L1
-->
