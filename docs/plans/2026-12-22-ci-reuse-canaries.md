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
