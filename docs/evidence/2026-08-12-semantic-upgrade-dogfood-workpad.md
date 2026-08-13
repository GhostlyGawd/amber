# Amber semantic-upgrade dogfood workpad

Date: 2026-08-12

Source commit: `6f9388e30ca838807de97a6f2a2b4592b76587e1`

Scope: dogfood repeated recall in an isolated project store and correct one
verified defect in the documented BM25-to-semantic upgrade path.

Completion state: `self-contained`

External gates: pull-request continuous integration only.

Evidence destination: this workpad.

Terminal action: `keep-draft` for owner review after continuous integration
passes.

Campaign controls: started 2026-08-12; correction cycles 0/2; unexpected live
failures 0/1; elapsed-time limit 120 minutes.

## Alignment

| Contract item | Normative level | Implementation | Test | Docs/example | Status |
|---|---|---|---|---|---|
| `doctor --fetch-model` completes the selected store's semantic-recall upgrade | Required | Download, configure, and re-embed active and aging memories in one command | Isolated pre/post journey plus CLI unit test | README, AGENTS.md, schema, and command help | Implemented |
| Non-searchable memories do not receive or retain vectors | Required | Existing atomic migration clears vectors outside active and aging state | Unit test includes a quarantined memory | Schema | Aligned |
| A failed vector migration does not replace prior vectors or model identity | Required | Existing `ReplaceEmbeddings` transaction remains the store authority | Existing rollback test | Schema | Aligned |
| Release, privacy, and external integration boundaries remain unchanged | Required | No release, telemetry, network-default, hook, MCP, or repository-setting change | Scope and diff review | README and privacy surfaces reviewed | Aligned |

## Reproduction

The representative project store used the same three decisions as Amber's
project-local dogfood store. It started with `init --project --defaults`, so
recall used the documented BM25-only floor.

The natural planning query `what should we work on next` returned no results.
The exact documented upgrade command, `amber doctor --fetch-model`, downloaded
and enabled `potion-base-8M`, but the same query still returned no results. A
doctor run reported all three active memories missing vectors while also
reporting `no issues found`. Only the separate `amber doctor --reembed` command
made the query return all three decisions through semantic ranking.

Expected behavior: when `doctor --fetch-model` succeeds, semantic recall is
ready for memories already in the selected store. The user must not discover a
second activation command after the documented upgrade reports success.

## Acceptance evidence

Worker evidence:

1. A fresh project store with three active decisions returned `[]` for
   `what should we work on next` on the BM25-only floor.
2. The updated `amber doctor --fetch-model` used the already downloaded model,
   reported `re-embedded 3 existing searchable memories; semantic recall
   ready`, and required no second activation command.
3. The same query then returned all three decisions with semantic ranks 1–3.
4. `amber doctor` reported `0 rows missing vectors` and no integrity, schema,
   FTS, permissions, or orphaned-link issue.
5. The focused CLI and store tests passed, including the new activation test,
   the existing non-searchable-row rule, and the existing atomic rollback test.

Pull-request continuous integration remains the external gate. The pull request
must stay open and draft for owner review even after that gate passes.

## Drift classification

- **Required conflict corrected:** the documented one-command upgrade enabled
  a provider but did not embed existing memories, so semantic recall remained
  ineffective after a successful command.
- **Documentation-only drift corrected:** command help did not explain that the
  upgrade must migrate the selected store.
- **Reviewed and unaffected:** retrieval scoring, memory schema, trust tiers,
  quarantine, privacy, telemetry, hooks, MCP, release state, landing-page copy,
  visual assets, and GitHub settings do not change.
- **Evidence limit:** the Product Design screenshot audit could not run because
  neither the in-app browser nor Chrome was available in this session. No
  visual or accessibility claim follows from this iteration.
