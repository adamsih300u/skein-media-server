# 0018. Public images on ghcr.io, built by GitHub Actions on main

- Status: Accepted
- Date: 2026-12-07

## Context
Every install built its own image, compiling FFmpeg from source. Others should
be able to pull a tested image on AMD64, ARM64 or an RK3588 board.

## Decision
Each push to `main` that passes the tests publishes
`ghcr.io/adamsih300u/skein-media-server`: `latest` and `sha-<commit>` (AMD64
and ARM64), plus `rockchip` and `rockchip-sha-<commit>`. Published images carry
Skein's own TMDB and fanart.tv keys when the repository secrets
`SKEIN_BUILD_TMDB_KEY` and `SKEIN_BUILD_FANART_KEY` are set.

## Consequences
- Image and tag names are now a public contract: renaming them breaks installs.
- `latest` follows `main`, not a release. Pin a `sha-` tag to stay put.
- Anyone can dig the built-in keys out of a public image. We accept that so a
  fresh install has metadata and artwork; the keys are registered for Skein
  alone and can be revoked.
- Architectures build natively on GitHub's runners, free while the repository
  is public. Build layers are cached in the same package under `cache-*` tags.
- No tag moves unless all three builds pass, so a Rockchip break holds back
  `latest` too.
