# 080: Unicode template casing

## Goal and scope

Preserve complete Unicode characters in `pascalCase` and `camelCase` without
changing ASCII behavior, word boundaries, helper registration, or dependencies.
Only these files may change:

- `temporal-workflows/internal/templating/funcs.go`
- `temporal-workflows/internal/templating/funcs_test.go`
- `temporal-workflows/internal/templating/engine_test.go`
- `docs/plans/080-unicode-template-casing.md`

## Steps and assumptions

1. Measure the baseline using installed Go 1.27.5 and the offline cache.
2. Add table-driven FuncMap and Render/RenderName regressions; observe failure
   before changing production code. Preserve every existing test.
3. Replace first-byte casing with `utf8.DecodeRuneInString` and Unicode rune
   casing, retaining whole-word lowercasing and the camelCase empty guard.
4. Format only allowed Go files, repeat checks, and record results for review.

Character means rune for valid UTF-8, not grapheme cluster. Locale-specific
casing, normalization, malformed-input policy, and splitting redesign are out
of scope. No unrelated coverage expansion or dependency/configuration changes.

## Verification

Run each from the repository root:

```sh
cd temporal-workflows && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go build -mod=readonly ./internal/templating
cd temporal-workflows && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -mod=readonly -count=1 ./internal/templating
cd temporal-workflows && GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -mod=readonly -race -cover -count=1 ./internal/templating
```

## Results and decisions

- Baseline: all three commands passed; freshly measured coverage was 78.2%,
  matching the historical 78.2% figure.
- Root cause: `lower[:1]` and `p[:1]` split a multibyte UTF-8 encoding after
  its first byte; casing that fragment corrupts the output.
- Follow the approved scoped testing decision: 90% is a reporting goal, not a
  completion gate; do not expand into unrelated tests to reach it.
- Red-before: the package test command compiled and ran successfully, then
  failed assertions in all six Unicode FuncMap cases for pascalCase/camelCase
  and all four new rendering cases. Outputs contained replacement runes and
  dangling UTF-8 bytes. ASCII and kebabCase/snakeCase cases did not fail.
- Green-after: all three exact verification commands above passed after the
  rune-aware fix. Race-enabled package coverage is 80.2%, up 2.0 percentage
  points from the measured and historical 78.2%; it is not 90%.
- Added coverage includes accented Latin, later multibyte words, Cyrillic,
  three-byte uncased characters, four-byte emoji, Unicode case boundaries,
  ASCII separators/camel/Pascal/acronyms/digits, and empty/delimiter input.
  Render and RenderName each exercise both dot-prefixed casing pipelines.
- Scope review: splitWords and all other production helpers are unchanged;
  existing tests and assertions are preserved. Go files were formatted with
  gofmt. No plan deviations or unrelated testing were needed.

## PR handoff

Title: `fix: preserve Unicode characters in template casing`

The change replaces byte-fragment casing with complete-rune casing, preserving
remaining bytes and existing splitting. The regressions demonstrably fail on
the original implementation and pass with the fix. Build, package tests, and
race/coverage tests pass offline on Go 1.27.5; coverage is 80.2%. This document
provides the summary and verification evidence for the factory's PR description.
Human review and mandatory host verification remain pending.
- Publication requires the host's `factory:orbit-unicode-v2` check; it is not
  a shell command and has not yet been reported as passing. Deliver for human
  PR review through the factory; no push, merge, auto-merge, or deployment.
