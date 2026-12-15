# 0085. Profiles set a minimum saving

- Status: Accepted
- Date: 2026-12-15

## Context
A conversion can finish with a file that is barely smaller than the
original, or larger. Replace then swaps a file for no gain. Keep both adds
a file that wastes space.

## Decision
A profile has "Minimum saving", a percent from 0 to 90. After the result
passes its checks, the worker compares sizes. If the result is not at least
that many percent smaller than the original, the worker deletes the result
and the job fails. The original stays untouched. 0 accepts any size and is
the default.

The check runs before the result is placed, so Replace and Keep both behave
alike. The failure message names both sizes and the saving. A failed job
does not retry on its own.

## Consequences
- A file that cannot reach the saving costs a full encode before it fails.
- Copy-only profiles accept the setting. A remux rarely saves much, so the
  admin sets 0 there.
- The rule lives in the shared `convert` package, so every worker agrees.
- Web gets the field. Other clients get a parity row with a reason.
