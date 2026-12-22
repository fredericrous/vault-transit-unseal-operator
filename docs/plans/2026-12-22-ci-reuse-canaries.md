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
- vault-transit-unseal-operator: platform (backend, lang:go, unix, tui left out: only CI YAML and a signer line, no Go or CLI output)

## Implementation review
- implementation-review (opus): approve-with-changes, delta approve. Fixed: summary reason; envtest timeouts. 88k, 99 s.
- platform (sonnet): approve-with-changes, delta approve. deliberate: trivy-action@master moved unchanged, filed. 60k, 140 s.
