# Amber documentation

- [Positioning](positioning.md) — the problem we solve, the claims we make (and refuse to make), and the sentence test every user-facing word must pass.
- [Problem map](problem-map.md) — documented user pains → existing solutions → gaps → Amber's answer, with sources.
- [Decision log (D1–D18, F1–F5)](decisions/DECISIONS.md) — what was chosen and why.
- [Threat model](threat-model.md) — memory poisoning and the six defenses.
- [Storage schema](schema.md) — the SQLite tables and the ops journal.
- [Interchange schema](interchange-schema.json) — the open `amber.v1` export format.
- [Extraction prompt](prompts/extract.md) — published verbatim.
- [Benchmarks](benchmarks.md) — methodology, judge prompt, and losses.
- [Privacy & security posture](privacy.md) — telemetry, scanning, permissions.
- [Consolidation](consolidate.md) — the never-delete maintenance pass.
- [Naming (F4)](naming.md) — why "Amber" is provisional.
- [Early user acquisition](week0-gate.md) — the active product-and-page loop; formal interviews are deferred.
- [Acquisition and terminal-demo evidence](evidence/2026-07-29-week0-and-terminal-demo-workpad.md) — recorded CLI output, landing-page audit, provenance, and the dated acquisition baseline.
- [First-use dogfood evidence](evidence/2026-07-30-first-use-dogfood-workpad.md) — clean source install, command discovery, initialization, and first recall.
- [Semantic-upgrade dogfood evidence](evidence/2026-08-12-semantic-upgrade-dogfood-workpad.md) — repeated-use recall failure, model activation, and existing-memory migration.
- [Empty-recall dogfood evidence](evidence/2026-08-13-empty-recall-dogfood-workpad.md) — human-readable recovery guidance with unchanged JSON and context contracts.

The decision log defines the implemented product choices. Positioning and the
problem map define public claims and their evidence. This directory also holds
the engineering references and dated acquisition evidence.
