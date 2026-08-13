# Amber empty-recall dogfood workpad

Date: 2026-08-13

Source commit: `25a44c52ffc7c72a5e72fee7534c89edb2f72afa`

Scope: dogfood a natural planning query on the documented BM25-only floor and
improve the empty result without changing retrieval or machine-facing output.

Completion state: `self-contained`

External gates: pull-request continuous integration before merge.

Evidence destination: this workpad.

Terminal action: mark ready and merge after pull-request validation passes,
then verify merged-main continuous integration under the owner's standing
approval for the Amber product loop.

Campaign controls: started 2026-08-13; correction cycles 1/2; unexpected live
failures 0/1; elapsed-time limit 120 minutes.

## Alignment

| Contract item | Normative level | Implementation | Test | Docs/example | Status |
|---|---|---|---|---|---|
| Empty human-readable recall explains the active mode | Required | Text output reports the embedder mode that executed recall | Focused formatter and clean CLI journey | README and recall help | Implemented |
| Empty human-readable recall gives a safe recovery step | Required | Text suggests project wording or the one-command semantic upgrade | Focused formatter and clean CLI journey | README and recall help | Implemented |
| Empty JSON remains `[]` | Required | Guidance runs only in the default text branch | Clean CLI journey | README and recall help | Aligned |
| Empty context remains empty | Required | Context rendering branch is unchanged | Clean CLI journey | README and recall help | Aligned |
| Retrieval, data, privacy, and external boundaries remain unchanged | Required | No search, store, trust, hook, MCP, telemetry, release, or setting change | Scope and diff review | Affected and unaffected surfaces reviewed | Aligned |

## Reproduction

A fresh project store was initialized with `amber init --project --defaults`
and given one active decision from Amber's real dogfood store. The natural
planning query `what should we work on next` had no lexical overlap with that
decision.

Before this change, text output contained only `no memories matched`. It did
not say that recall was using the BM25-only lexical floor, distinguish a real
empty store from a vocabulary mismatch, or point to the documented semantic
upgrade. JSON returned `[]`, and context output was empty; both machine-facing
contracts were correct and must remain unchanged.

Expected behavior: human-readable output explains the active mode and gives a
specific recovery path. Machine-facing output remains stable and silent.

## Acceptance evidence

Worker evidence:

1. The same fresh BM25-only store now reports `no memories matched`, identifies
   `BM25-only lexical search`, and suggests project-specific terms or
   `amber doctor --fetch-model`.
2. A filtered empty recall also suggests broadening the filters.
3. The same empty query still returns exactly `[]` in JSON mode and zero bytes
   in context mode.
4. Focused tests cover lexical and active-semantic guidance, runtime embedding
   failure, pre-embedding filter exits, expanding `--history`, and the exact
   JSON and context command output.
5. `gofmt -l .`, `go vet ./...`, `go test ./...`, `go build ./cmd/amber`, and
   `git diff --check` passed.

Pull-request continuous integration remains the external gate before the
standing merge authority applies. Merged-main continuous integration will be
verified as live closeout evidence before this iteration reports completion.

Independent review found and corrected four issues before publication: guidance
now distinguishes successful, failed, and filter-skipped query embedding;
mixed-scope recall excludes model-mismatched stores from its mode signal; and
`--history` no longer triggers advice to broaden filters.

## Drift classification

- **Implementation-defined omission corrected:** text recall exposed an empty
  result without explaining the active lexical mode or a recovery path.
- **Documentation-only drift corrected:** README and recall help did not define
  the distinct human-readable and machine-facing empty-result contracts.
- **Reviewed and unaffected:** search ranking, embeddings, memory schema,
  trust tiers, quarantine, privacy, telemetry, hooks, MCP, release state,
  landing-page copy, visual assets, and GitHub settings do not change.
- **Visual review not applicable:** this iteration changes terminal text only;
  no rendered web or graphical surface changes.
