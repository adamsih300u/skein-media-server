# 0096. A worker converts one file at a time

- Status: Accepted
- Date: 2026-12-28

## Context
"Background jobs" (ADR 0083, decision 4) is one limit for conversions, intro detection, scrub previews and language listening. Above 1, it also lets several conversions run on one worker. On 2026-12-28 all four running conversions were on one Orange Pi 5+ while another worker was nearly idle. The busy worker had 2.5 GB of 16 GB memory free and a load of 38.

Lowering "Background jobs" to 1 fixes that, but then previews and detection wait hours behind each conversion.

## Decision
A worker runs at most one conversion at a time, whatever its "Background jobs" limit. Other background jobs use the slots that remain. The rule is fixed: there is no setting for it.

This narrows decision 4 of ADR 0083. The rest of that decision stands.

## Consequences
- Conversions spread across workers. The number running at once is at most the number of workers.
- One worker alone converts its queue one file at a time, even on a large machine. A setting needs a new ADR.
- A conversion no longer competes with another conversion for memory on the same worker. It still shares the worker with other background jobs.
