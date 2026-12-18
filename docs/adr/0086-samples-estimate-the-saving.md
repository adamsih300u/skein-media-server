# 0086. VMAF samples estimate the saving, and there are more of them

- Status: Accepted (CRF consequence superseded by 0089)
- Date: 2026-12-17

## Context
The minimum saving (ADR 0085) is checked after the full encode. On the
Rockchip workers, 104 of 145 failed jobs ran a full encode and then failed
the check. The VMAF search (ADR 0076, 0083) already encodes samples of the
file, so it knows their size before the full encode starts. The search
scores 4 to 12 samples, one per 10 minutes of runtime.

## Decision
1. **Estimate.** After each try, the search estimates the result size from
   its samples. The source samples give the video bitrate. The encoded
   samples give the share of it the encode keeps. Everything else (audio,
   subtitles) counts at its present size.
2. **Early stop.** The job fails before the full encode when the estimated
   saving is more than 5 points below the profile's minimum. It stops at a
   try that misses the VMAF target and falls short, because the search can
   only go to a larger file from there. It also checks the quality it
   chooses. The message says the figure is an estimate and names both sizes.
3. **Exact check stays.** A job the estimate passes is still checked after
   the full encode (ADR 0085).
4. **More samples.** One sample per 8 minutes of runtime, at least 6 and at
   most 14. This supersedes decision 2 of ADR 0083.

## Consequences
- Most short-saving jobs fail within the search, not after hours of encoding.
- A file whose estimate is within 5 points of the minimum still costs a full
  encode.
- Re-encoded or extra audio tracks are not in the estimate. A profile that
  keeps the original audio track too may pass the estimate and fail the
  exact check.
- CRF profiles have no samples, so they keep the exact check only.
- The search encodes about half again as many samples on an episode, so it
  takes longer.
- The rule lives in the shared `convert` package. No client changes.
