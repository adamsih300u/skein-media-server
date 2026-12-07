# 0009. Transcode settings are admin-set; viewers share the scratch space

- Status: Superseded by 0010
- Date: 2026-12-07

## Context
Pacing (ADR 0008) was tuned by environment variables, and each stream had its
own byte cap, so enough streams could still fill the scratch space. Admins
should tune this in the product.

## Decision
Transcode settings are stored in the database and edited by admins; the
environment only supplies defaults until they are saved. Each stream may use
up to its own cap or an equal share of the scratch space, whichever is less.
The size of the scratch filesystem stays a deployment setting.

## Consequences
- Every transcode pod follows the same settings, against its own scratch.
  Other pods pick up a change when they next start a video.
- A tenth of the scratch space is left free. When a viewer joins a nearly full
  space, others shrink only as they play on, so use can briefly overshoot.
- The server cannot resize a tmpfs, so more space means changing
  `SKEIN_TRANSCODE_SIZE` and redeploying.
