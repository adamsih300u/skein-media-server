# Plan: Language filter (2026-12-08)

Mute swearing during playback. See ADR 0026 and 0027. Built on 2026-12-08.

## Timing words
1. A speech engine transcribes the title and gives each word a time.
2. Skein compares the result with the title's text subtitles.
3. If the engine misses a listed word, or hears it unsurely, Skein mutes the whole subtitle line.
4. In surround sound, the engine hears the centre channel only.
5. Each mute starts 0.2 s early and ends 0.2 s late.

The unsure rule, the centre channel and the wider mutes came after the trial. They are not measured.

## Trial
10 minutes of *Patriots Day* with 68 listed swear words. Both engines used medium.en with 4 threads on a busy host.

| Engine | Method | Listed words matched or covered | Silence | Transcription time |
|---|---|---|---|---|
| whisper.cpp | Engine only | 43 of 68 | 60 s | 3659 s |
| whisper.cpp | Engine and whole lines | 68 of 68 | 93 s | |
| faster-whisper | Engine only | 46 of 68 | 35 s | 6287 s |
| faster-whisper | Engine and whole lines | 68 of 68 | 69 s | |

- A match means the same word within 1.5 s of its line. It does not prove the word is silent.
- The whole-line result assumes the subtitles are in step with the audio.
- whisper.cpp invents a repeated line from 393 to 411 s.

## Engine
Skein uses faster-whisper. It matches more words, silences less and invents no repeated line.

## Accuracy test
1. Make muted copies of three clips from different films.
2. Listen to each clip.
3. Pass: you hear no listed swear word, and the silence is acceptable.

| Clip | Result |
|---|---|
| *Patriots Day* | Pass |
| *Plane* | Waived |
| *Twisters* | Waived |

On *Patriots Day* a little swearing slipped through in noisy scenes.

## Admin screens
Choose **Filter language** on a movie, episode, season or series. Manage the rest in **Admin > Language filter**.

Titles tab:
- Status: Waiting, Analyzing (percent done), Ready, Failed (reason)
- Warning: No text subtitles. The title is analyzed from its audio. A subtitle file added later applies without a new analysis.
- Actions: Move to top, Cancel, Retry, Analyze again, Remove
- Queue: Pause, Resume

Words tab. One list applies to every filtered user (decided 2026-12-08):
- Categories: Strong, Mild, Blasphemy, Sexual
- Always mute: your words
- Never mute: your exceptions

Review, per title:
- Each mute with its time, word and subtitle line
- Actions: Unmute, Restore, Mute line
- Marks on whole-line mutes and judgement calls

Turn the filter on for a user in **Admin > Users**.

## Improve
- Speed up analysis. At the trial rate, a two-hour film takes about 21 hours.
- Try forced alignment: time the subtitle words against the audio. This can replace most whole-line mutes.

## Subtitle coverage
Counted on 2026-12-08 from the tracks inside each file. Subtitle files beside a video add few movies.

| Library | Titles | Text subtitles inside |
|---|---|---|
| Movies | 2290 | 555 |
| TV | 36283 | 15026 |

## Open
- Play a mute from the review list.
- Detect a subtitle file that is out of step.
- A swear word that the subtitles omit depends on the engine alone.
- Subtitles on screen still show the words.
- Publish the speech image.
