# Capability Audit Runbook

## Purpose

The capability audit determines, with evidence, which capabilities exist and are
proven, partial, stubs, or missing. It drives the roadmap. No guessing.

## States

- PROVEN: implemented, automated tests pass, independent expected result/oracle
  reconciles, expert signoff recorded.
- UNPROVEN: implemented but no tests or no oracle. Treated as risk.
- PARTIAL: works for some countries, company profiles, or edge cases.
- STUB: UI/flag/route exists, logic missing or disabled.
- MISSING: in catalog (required), no implementation.
- OUT_OF_SCOPE: explicitly excluded with owner signoff.

Rule: no evidence = not PROVEN. Unknown counts as fail.

## Run

```bash
node tools/capability-audit.mjs
```

Outputs:
- artifacts/capability-states.json
- artifacts/capability-scores.json
- artifacts/gap-register.json (+ .csv)
- docs/CAPABILITY-DASHBOARD.md
- docs/ROADMAP-GENERATED.md

## CI gate

```bash
node tools/capability-audit-gate.mjs
```

Fails if: a capability has no state, a config toggle has no coverage, a country
pack has no statutory oracle, a PROVEN claim lacks evidence, or an empty buyer
requirements set has no meta gap.

## Marking a capability PROVEN

1. Ensure real use evidence exists (route 2xx in launch audit, or table touched).
2. Ensure an independent oracle reconciles (pack rule test, scenario result, or
   factory proof).
3. Add an entry to tools/capability-signoffs.json:
   {"capabilityId":"route:GET /v1/...", "evidence":["route-use","..."],
    "signedOffBy":"<owner>", "signedOffAt":"YYYY-MM-DD"}.
4. Re-run the audit and gate.

## Marking a capability PARTIAL

Add an entry to tools/capability-partial-flags.json:
{"capabilityId":"...", "failingFactor":"country KE", "note":"..."}.

## Out of scope

Add an entry to tools/capability-scope.json with owner and signoff.

## Buyer requirements

Import RFP/buyer requirements into tools/buyer-requirements.json. Until then,
the audit records a meta gap (catalog incomplete).