---
status: active
branch: prog/follow-ups/f343-github-template-families-canaries
canonical: decisions:docs/plans/2026-12-22-ci-reuse-canaries.md
canonical-plan-id: p-01MAE7C587QCGNPDAFTN5JEDMD
phases: [2, 4]
ticket: decisions:follow-ups/f343-github-template-families-canaries
---
# CI reuse canaries, Rust and Go (vault operator)

The operator is the Go canary: main reuses the merged pull request's passing
`test` leg on the same tree and signs it. The plan is in decisions.

## Code review
- vault-transit-unseal-operator: platform (backend, lang:go, unix, tui left out: CI YAML, a signer line and a dependency bump, no Go source or CLI output)

## Decision log
- 2026-12-22 — PR #20's `Validate PR` was red on `govulncheck` findings that predate it (Go 1.26.11, x/net, yamlutils): the security bump rides this PR (go.mod, go.sum, Dockerfile). Phase 4 takes another module bump. govulncheck: 6 affecting before, 0 after.

## Implementation review
- implementation-review (opus): approve-with-changes, delta approve. Fixed: summary reason; envtest timeouts. 88k, 99 s.
- platform (sonnet): approve-with-changes, delta approve. deliberate: trivy-action@master moved unchanged, filed. 60k, 140 s.
- security bump delta: implementation-review approve-with-changes (plan notes fixed), platform approve. 58k, 39 s.

## Module bump (phase 4)
github.com/go-logr/logr v1.4.3 to v1.4.4: `go.mod`, `go.sum`. The PR's `test` job runs; main's run reuses it.
