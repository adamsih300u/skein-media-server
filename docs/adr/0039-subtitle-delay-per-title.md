# 0039. The admin sets a subtitle delay per title

- Status: Accepted
- Date: 2026-12-09

## Context
A downloaded subtitle file can be timed for another cut of the film. In *Chain Reaction* the cues start a steady 2 s before the speech, measured against the speech engine over the whole film. The language filter mutes whole lines from cue times (ADR 0026), so those mutes start early too.

## Decision
The admin sets a delay in milliseconds for one title. The server applies it in one place for every consumer.

- `PUT /items/{id}/subtitle-delay` stores it, between -60 s and 60 s. Zero removes it.
- `GET /items/{id}/subtitles/{index}` moves every cue by the delay, before the word blanking of ADR 0038. WebVTT and SubRip both follow.
- The language filter moves its subtitle lines by the same delay before it matches them to the speech. Whole-line mutes follow.
- Engine-timed mutes come from the audio and do not move.
- A delayed track is sent with `Cache-Control: private, no-cache`, because the delay can change.
- The admin sets it on the title's review screen under Language filter.

## Consequences
- Every client shows the corrected subtitles with no client change.
- Manual line mutes and undone mutes are stored by start time. A changed delay moves whole-line starts, so set the delay before you review.
- The delay does not change a file's own subtitle times. Removing it restores them.
- The delay is not found automatically. The admin enters it.
