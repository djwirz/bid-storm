# bid-storm: instructions for Claude

A Go load generator and recording proxy that capture every stage of a bid storm, Python and DuckDB to check and summarize the recordings, and a static TypeScript and D3 site that goes deep on the data. First target: Holdfast. Use they/them for Dan.

## Status
Design accepted (PR #1). Version one is built (slices 1a to 2d): `make storm` records a storm against a local Holdfast, `make check` judges it, `make site` builds the pages, `make test` tests the code (README). Live at https://bid-storm.pages.dev, deployed from `main`. Beyond version one: spec §8, not designed, except the Holdfast and holdfast-ex comparison, which is built (slices 3a to 3e, ADRs 0012 to 0015; seven recordings, six usable, five slots empty, reported as run at `comparison.html`). Format: `docs/recording-format.md`. Background: `~/projects/build-plan/research/bid-storm-scoping-2026-11-26.md`.

## How we work
- Pull requests only; never push to `main`. Merged PRs are the project's record.
- Spec first, then one thin end-to-end slice per PR. Start each slice in plan mode. Finish a slice before starting the next.
- Every decision that would be expensive to reverse gets an ADR in `docs/adr/` (format: ADR 0001). Don't decide silently in code.
- ADRs are written as `Accepted` in the PR that adds them; merging is the acceptance. Never rewrite a merged ADR's decision: add a new ADR that supersedes it.
- When the spec and the code disagree, stop and ask; update the spec in the same PR if the decision changes.
- Go is newer ground: explain the Go idea behind each new piece briefly in the PR description.
- Built with Claude Code. The case study says so once, briefly, under "How it was built"; mistakes go under "What went wrong" without attributing them to the AI. Note real mistakes in PR descriptions.

## Constraints
- Go stays small (generator and proxy). Python where it fits. TypeScript for the site only.
- Targets are black boxes. `~/projects/holdfast` and `~/projects/holdfast-ex` are read-only from here.
- Load only local or Dan's own throwaway deployments. Never the live demo or Stripe's API.
- Measure honestly: open-model load, spread over repeats, say what a run can't show.
- Never employer code, data or names beyond what's public. Synthetic data only.
- Recordings never contain cookies, keys or secrets.
- Free tiers first; a budget alarm before anything paid is deployed. No Terraform for its own sake.
- Check current library versions and APIs against their docs before pinning them.
- Target depth: deployed, tests and CI, ADRs, observability.
- Numbers in docs: honest estimates in words, never false precision.
