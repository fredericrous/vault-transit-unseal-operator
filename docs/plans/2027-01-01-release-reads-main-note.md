---
status: active
branch: prog/follow-ups/f545-vault-operator-release-and-trivy-pin
ticket: decisions:follow-ups/f545-vault-operator-release-and-trivy-pin
plan-id: p-01MB84KNDTT3MA3SEH6JPWRZYJ
---
# The release ships on main's signed note; trivy-action is pinned

## Review panel
📍 vault-transit-unseal-operator · 2 phases · 2 releases · next: Phase 1: land the plan, then the workflow commit, PR, merge on green. Panel: backend, platform (sonnet-5-6).
**Verdicts:** 2 approve; 0 carried; words 525 → 695 (×1.32).
👉 **Decide:** none — approve if shipping only on main's verified `ci-main-go` note is the wanted release gate.
**Changed by review:** fresh-clone accept/refuse check of the gate; post-merge trivy check; rollback by next tag.
Round 1: backend, platform approve-with-changes (8 findings, 6 applied, 2 duplicates); codex: not run.

## Picture

```
 today                              after this plan
 -----                              ---------------
 tag v* --> release job             tag v* --> evidence job
            |                                  | waits for main's note
            +-> make test || true              | ci-main-go, verified
            |   (red still ships)              |
            +-> image, chart, notes            +--no note--> refused
                                               |
                                               +--> release job
                                                    image, chart, notes
```

A tag used to ship after a test run whose failure was ignored; after this
plan it ships only when main's signed `ci-main-go` note covers its tree.

## Goal

From the ticket: "The release no longer ignores a failing suite, and no action
is referenced by a branch. Done when the PR is merged on green."

Today `release.yml` re-runs the tests on the tag unless a laptop note covers
`pre-push-go-test`, and ends them with `make test || true`, so a red Ginkgo
suite still ships an image. Since f343, main's `sign` job signs `ci-main-go`
for every tree main's `test` job passed (or reused from its pull request).
`aquasecurity/trivy-action@master` is referenced by a branch in both
`ci.yaml` and `release.yml`.

## Phases

- [ ] Phase 1 — one PR: `.github/workflows/release.yml`, `.github/workflows/ci.yaml`, `.github/workflows/RELEASE_AUTOMATION.md`; merge on green
- [ ] Phase 2 — decisions: `docs/programmes/follow-ups/f545-vault-operator-release-and-trivy-pin.md` Resolution, status closed

Phase 1's changes:

1. `release.yml`: a new `evidence` job, copied from greengate's Go template
   (`templates/ci/github/go.yaml`, job `evidence`, with its
   `greengate main note` and `greengate main verified` blocks verbatim). It
   waits up to 45 min for main's note naming `ci-main-go` on the tagged tree,
   then verifies it with `greenharness/greensummit@7e00ef1… # v2.1.0`
   (`principal: ci@main`, `platform: linux`) and fails unless the gate is
   verified. Runner `ubuntu-latest`, as the rest of this repository.
2. `release.yml`: the `release` job `needs: evidence`. Its `Attestation
   check`, `Set up Go`, `Cache Go modules`, `Install dependencies` and `Run
   tests` steps go: the release re-runs no test, so no `|| true` is left.
3. Both files: `aquasecurity/trivy-action@master` becomes
   `aquasecurity/trivy-action@ed142fd0673e97e23eac54620cfb913e5ce36c25 # v0.36.0`
   (the commit of the signed, verified tag v0.36.0, an ancestor of master).
   Its inputs (`image-ref`, `format`, `output`, `severity`, `exit-code`)
   exist at that commit.
4. `RELEASE_AUTOMATION.md`: "Build and test the operator" (and any matching
   diagram label) becomes: the release ships on main's note and runs no test.

## Consequences

- A tag on a tree main never passed (red main, an unmerged commit) is
  refused with the template's what/why/next. A tag on a `[skip ci]` chart
  bump commit starts no workflow (GitHub's skip rule), so nothing ships.
  The release's own chart bump lands as `[skip ci]` after the tag, so the
  next release tags a later merge commit, never the bump.
- `ci.yaml`'s other floating references (`@v4`, `@v3`) are tags, not
  branches, and stay; pinning them all is not this ticket.

## Rollback

Revert the PR's merge commit through a new PR. A tag runs the `release.yml` of
its own commit, so a tag already pushed keeps the old workflow: tag the new
merge commit with the next version, never move a tag.

## Verification

- `actionlint .github/workflows/*.y*ml` reports nothing new in the lines this
  PR writes, except SC1007 on the template's own `local ... said= named=` line
  (main already fails actionlint on other files).
- After the merge, main's CI run: `security-scan` concludes success at the
  pinned trivy-action and its SARIF upload succeeds.
- `grep -rn 'uses:.*@\(master\|main\)' .github/workflows` finds nothing, and
  no `|| true` follows a test command.
- The two copied blocks diff equal to greengate main's template.
- No release is cut by this ticket (no product change); the pull request's
  checks are green and it is merged.
- In a fresh clone after the merge, on origin/main once its `sign` job passed:
  the copied `gg_main_note ci-main-go <tree> 0 1` returns 0 and
  `greensummit covered --principal ci@main --platform linux` lists
  `ci-main-go`; the same function on a tree with no note (the empty tree,
  `4b825dc642cb6eb9a060e54bf8d69288fbee4904`) returns 1 with what/why/next.

## Non-goals

- Pinning the tag references (`@v4`, `@v5`) of the other actions.
- Cutting a release: nothing the image holds changes.

## Code review
- vault-transit-unseal-operator: platform (backend left out: CI YAML only, no service code; implementation-review covers the rest)
- decisions: none — markdown only (Phase 2 writes the ticket's Resolution and status)

## Full reviews (reference)

- Round 1, backend (sonnet): approve-with-changes, 5 findings (1 high: verification never runs the gate; 1 medium: trivy pin unexercised by PR checks; 3 low: `[skip ci]` tag wording, RELEASE_AUTOMATION.md definite, decisions Code review line), all accepted. 38k, 37 s.
- Round 1, platform (sonnet): approve-with-changes, 3 findings (1 medium post-merge checks and 1 low doc line, both duplicates applied through backend; 1 low rollback, accepted). 40k, 27 s.
- Round 2, backend (sonnet): approve, all resolved, nothing new. 41k, 31 s.
- Round 2, platform (sonnet): approve, all resolved, nothing new. 26k, 37 s.
- Words 525 → 695 (×1.32): the high finding and the two wrong-statement fixes are exempt; the rest protect post-merge detection (trivy pin) and the no-moved-tag rollback.
- codex: not run (ticket session in a drive).

### Implementation review
- implementation-review (opus): approve-with-changes, 4 low. Fixed: #2 AGENTS.md in the log, #4 the tag recipe. #3 recorded in the log (the panel-bound body stays). #1 the Phase 1 tick waits for the merge the phase names. 43k, 44 s.
- platform (sonnet): approve, no findings; notes the 6.28.0 note block fails on the first unreadable poll (in the log). 30k, 17 s.
- platform (sonnet, with its review brief): approve-with-changes, 1 low: the pre-release recipe tagged any HEAD; fixed (tag a green merge commit of main). 37k, 38 s.
- Delta (implementation-review and platform): both 1 low, the same: the pre-release sentence omitted the `Chart.yaml` bump on main and the chart update; fixed. Gating those for pre-releases is outside this ticket.

### Decision log
- 2027-01-01 — The two marked blocks match greengate 6.28.0's embedded copies (`greengate ci-snippets`), not greengate main's newer template: the pre-commit `ci-snippets` check compares against the installed release, and a later release updates them the same way. decided-by: agent (ADR-0080). With it, the SC1007 exception in Verification no longer arises, and Verification's "diff equal to greengate main's template" reads as "match greengate 6.28.0's embedded copies"; the 6.28.0 note block ends on the first unreadable poll (exit 3) where main's retries, so a network blip fails the release and a re-run recovers.
- 2027-01-01 — `AGENTS.md` is regenerated by `greengate agents-md` for 6.28.0 (the pre-commit check asked for it); generated, not hand-edited. `RELEASE_AUTOMATION.md`'s tag recipe also says to tag a green merge commit of main and lists the evidence wait.
- 2027-01-01 — Verification run before the push: fresh clone of origin/main (a323208), the copied `gg_main_note ci-main-go <tree> 0 1` returned 0 on main's tree and 1 with what/why/next on the empty tree; greensummit's `verify.sh --principal ci@main --platform linux --json` printed `["ci-main-go"]`.

<!-- panel: repos=vault-transit-unseal-operator adds= reviewers=backend,platform body-sha=bc2e88a28703 -->
