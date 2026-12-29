# 0097. Rockchip decodes AV1 that its container labels interlaced

- Status: Accepted
- Date: 2026-12-28

## Context
ADR 0095 keeps every video marked interlaced on the CPU, because the Rockchip decoder deinterlaces it. AV1 has no interlaced coding. A field order on an AV1 stream comes from the container, usually copied from the file it was converted from.

26 AV1 files in the library carry that label. Their scrub previews run on the CPU, pass the 15 minute limit and fail. They retry an hour later and hold every preview slot while they run.

A test on an Orange Pi 5+ compared the chip with the CPU on two of these files, 300 frames at two places in each. All 1,200 frames were identical at 10 bits. Converted to 8 bits, one color channel differs slightly (about 52 dB PSNR), because the two decoders hand over different pixel formats and FFmpeg rounds them differently.

## Decision
`hwenc.Report.DecodeArgs` ignores the field order of an AV1 stream. Rockchip decodes it under the other rules of ADR 0095: 4:2:0, up to 10-bit.

This narrows the interlaced rule of ADR 0095 to the other codecs. The rest of that decision stands.

## Consequences
- Scrub previews, conversions, credits detection and playback of these files use the chip.
- Conversions still deinterlace by the label, so a labelled AV1 file passes through the deinterlace filter as before.
- Workers must run this version: each worker decides how it decodes.
