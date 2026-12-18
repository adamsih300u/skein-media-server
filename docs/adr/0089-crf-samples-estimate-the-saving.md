# 0089. CRF profiles with a minimum saving estimate it from samples

- Status: Accepted
- Date: 2026-12-18

## Context
ADR 0086 estimates the saving from the VMAF search's samples and stops a
short job before the full encode. CRF profiles have no search, so they keep
only the exact check after the full encode. Film grain profiles (ADR 0088)
are CRF and encode in software, which takes hours per file on the workers.
A CRF job that misses the minimum costs that whole encode.

## Decision
1. **Every minimum saving gets an estimate.** A CRF profile with a minimum
   saving above 0 cuts the same samples as the VMAF search (ADR 0086) and
   encodes each once at the profile's CRF. It stops the job before the full
   encode on the same rule: more than 5 points below the minimum.
2. **No minimum, no samples.** A CRF profile with a minimum of 0 goes
   straight to the full encode, as before.
3. **Exact check stays.** A job the estimate passes is still checked after
   the full encode (ADR 0085).
4. **One sample cutter.** The VMAF search and the CRF estimate share it, so
   both modes sample a file the same way.

This supersedes the consequence of ADR 0086 that CRF profiles keep the
exact check only.

## Consequences
- A CRF job that cannot reach its minimum fails after 6 to 14 short sample
  encodes, not after the full encode.
- Every CRF job with a minimum spends that sample time, also when it
  passes. In software x265 on the workers this is minutes per file.
- The job shows the "Encoding samples" stage for both modes. Its progress
  bar gives the samples the first fifth, as the VMAF search does.
- The error names the fix for the mode: the VMAF target or the CRF.
- The rule lives in the shared `convert` package. No client changes.
